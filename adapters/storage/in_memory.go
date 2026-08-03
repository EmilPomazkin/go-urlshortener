package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"gitGo/domain"
	"gitGo/ports"
	"os"
)

type InMemoryStorage struct {
	urls map[string]domain.Url
	id   ports.IdGenerate
}

func NewMemorySaver(id ports.IdGenerate) *InMemoryStorage {
	json, err := CheckJson("url.json")
	if err != nil {
		panic(err)
	}
	return &InMemoryStorage{
		urls: json,
		id:   id,
	}
}

func (i *InMemoryStorage) Save(ctx context.Context, url domain.Url) string {
	id := i.id.GenerateID(url.Url)
	i.urls[id] = url
	return id
}

func (i *InMemoryStorage) FindById(ctx context.Context, id string) (domain.Url, error) {
	url, ok := i.urls[id]
	if !ok {
		return domain.Url{}, fmt.Errorf("Ошибка не тот id")
	}
	return url, nil
}

func CheckJson(path string) (map[string]domain.Url, error) {
	fil, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Ошибка получения файла. Путь: %v", path)
	}
	var result map[string]domain.Url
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
