package main

import (
	"context"
	"fmt"
	"gitGo/adapters/api"
	"gitGo/adapters/idgen"
	"gitGo/adapters/storage"
	"hash/fnv"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/redis/go-redis/v9"
)

const (
	port = "9090"
	ttl  = 5 * time.Minute
)

func main() {
	redisConn := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Адрес и порт сервера Redis
		Password: "",               // Пароль, если установлен
		DB:       0,                // Номер базы данных (по умолчанию 0)
	})
	hasher := idgen.NewFNVIdGenerator(fnv.New64a())
	// store := storage.NewMemorySaver(hasher)
	store := storage.NewRedisStorage(redisConn, hasher, ttl)
	method := api.NewURLHandler(store, port)
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
			"http://127.0.0.1:5500",
			"http://localhost:5500",
		},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	r.Post("/", method.UrlForm)
	r.Get("/{id}", method.UrlRedirect)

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

	// store.WriteJson("url.json")

	log.Println("Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
}
