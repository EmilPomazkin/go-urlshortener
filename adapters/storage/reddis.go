package storage

import (
	"context"
	"fmt"
	"gitGo/domain"
	"gitGo/ports"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStorage struct {
	conn *redis.Client
	id   ports.IdGenerate
	ttl  time.Duration
}

func NewRedisStorage(
	conn *redis.Client, id ports.IdGenerate, ttl time.Duration,
) *RedisStorage {
	return &RedisStorage{
		conn: conn,
		id:   id,
		ttl:  ttl,
	}
}

func (r *RedisStorage) Save(ctx context.Context, url domain.Url) (string, error) {
	gen := r.id.GenerateID(url.Url)
	if err := r.conn.Set(ctx, gen, url.Url, r.ttl).Err(); err != nil {
		return "", err
	}
	return gen, nil
}

func (r *RedisStorage) FindById(ctx context.Context, id string) (domain.Url, error) {
	val, err := r.conn.Get(ctx, id).Result()
	if err != nil {
		// Специальная проверка на случай, если ключ не найден
		if err == redis.Nil {
			return domain.Url{}, fmt.Errorf("Ключ %v не найден", id)
		} else {
			panic(err)
		}
	}
	return domain.Url{Url: val}, nil
}

func test() {
	ctx := context.Background()

	// Создание клиента с настройками подключения
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Адрес и порт сервера Redis
		Password: "",               // Пароль, если установлен
		DB:       0,                // Номер базы данных (по умолчанию 0)
	})
	// Рекомендуется закрыть клиент по завершении работы
	defer rdb.Close()

	// Проверка подключения командой PING
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		panic(fmt.Sprintf("Не удалось подключиться к Redis: %v", err))
	}
	fmt.Println("Подключено успешно:", pong) // Выведет: PONG

	// Получение значения
}
