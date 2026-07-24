package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"hash"
	"hash/fnv"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	gonanoid "github.com/matoous/go-nanoid/v2"
)

const port = "9090"

type urlStorage interface {
	Save(url Url) string
	FindById(id string) (Url, error)
}

type idGenerate interface {
	GenerateID(string) string
}

type idFNV struct {
	hasher hash.Hash64
}

type idNano struct{}

type urlAPI struct {
	storage urlStorage
}

type InMemoryStorage struct {
	urls map[string]Url
	id   idGenerate
}

type Url struct {
	Url string `json:"url"`
}

func (i *idFNV) GenerateID(url string) string {
	i.hasher.Write([]byte(url))
	hasBytes := i.hasher.Sum(nil)
	i.hasher.Reset()
	encoded := base64.RawStdEncoding.EncodeToString(hasBytes)
	return encoded
}

func (i *idNano) GenerateID(url string) string {
	id := gonanoid.Must(10)
	return id
}

func (u *urlAPI) urlForm(w http.ResponseWriter, r *http.Request) {
	var url Url
	err := json.NewDecoder(r.Body).Decode(&url)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	id := u.storage.Save(url)

	defer r.Body.Close()

	fmt.Fprintf(w, "http://localhost:%v/%v", port, id)
}

func (u *urlAPI) urlRedirect(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	url, err := u.storage.FindById(idStr)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
	}
	http.Redirect(w, r, url.Url, http.StatusFound)
	fmt.Fprintf(w, "ответ: %v", idStr)
}

func CheckJson(path string) (map[string]Url, error) {
	fil, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Ошибка получения файла. Путь: %v", path)
	}
	var result map[string]Url
	err = json.Unmarshal(fil, &result)
	if err != nil {
		return nil, fmt.Errorf("Ошибка кодирования файла. Путь: %v", path)
	}
	return result, nil
}

func (i *InMemoryStorage) WriteJson(path string) {
	// Создание или открытие файла
	file, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// Запись JSON в файл с форматированием
	encoder := json.NewEncoder(file)
	err = encoder.Encode(i.urls)
	if err != nil {
		panic(err)
	}
}

func NewMemorySaver(id idGenerate) *InMemoryStorage {
	json, err := CheckJson("url.json")
	if err != nil {
		panic(err)
	}
	return &InMemoryStorage{
		urls: json,
		id:   id,
	}
}

func (i *InMemoryStorage) Save(url Url) string {
	id := i.id.GenerateID(url.Url)
	i.urls[id] = url
	return id
}

func (i *InMemoryStorage) FindById(id string) (Url, error) {
	url, ok := i.urls[id]
	if !ok {
		return Url{}, fmt.Errorf("Ошибка не тот id")
	}
	return url, nil
}

func main() {
	hasher := &idFNV{
		hasher: fnv.New64a(),
	}
	storage := NewMemorySaver(hasher)
	method := &urlAPI{
		storage: storage,
	}
	r := chi.NewRouter()
	r.Post("/", method.urlForm)
	r.Get("/{id}", method.urlRedirect)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%v", port),
		Handler:      r,
		ReadTimeout:  5 * time.Second,   // таймаут на чтение запроса
		WriteTimeout: 10 * time.Second,  // таймаут на запись ответа
		IdleTimeout:  120 * time.Second, // таймаут для keep-alive соединений
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	storage.WriteJson("url.json")

	log.Println("Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
}
