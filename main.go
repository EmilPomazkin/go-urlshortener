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

	"github.com/caarlos0/env/v11"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	Port        string `env:"PORT"`
	Redis_url   string `env:"REDIS_URL"`
	Redis_pass  string `env:"REDIS_PASSWORD"`
	Redis_db    int    `env:"REDIS_DB"`
	Redis_ttl   int    `env:"REDIS_TTL"`
	Cors_origin string `env:"CORS_ORIGIN"`
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}
	var cfg Config
	ctx := context.Background()
	env.Parse(&cfg)
	// TODO  Добавить проверку на подключение
	redisConn := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis_url,  // Адрес и порт сервера Redis
		Password: cfg.Redis_pass, // Пароль, если установлен
		DB:       cfg.Redis_db,   // Номер базы данных (по умолчанию 0)
	})
	redisStatus := redisConn.Ping(ctx).Err()
	if redisStatus != nil {
		log.Fatal(fmt.Sprintf("Redis error: %v", redisStatus))
	}

	hasher := idgen.NewFNVIdGenerator(fnv.New64a())
	// store := storage.NewMemorySaver(hasher)
	store := storage.NewRedisStorage(redisConn, hasher, time.Duration(cfg.Redis_ttl)*time.Second)
	method := api.NewURLHandler(store, cfg.Port)
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
			cfg.Cors_origin,
		},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	r.Post("/", method.UrlForm)
	r.Get("/{id}", method.UrlRedirect)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%v", cfg.Port),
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

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
}
