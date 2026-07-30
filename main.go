package main

import (
	"context"
	"fmt"
	"gitGo/adapters/api"
	"gitGo/adapters/idgen"
	"gitGo/adapters/storage"
	"gitGo/app"
	"hash/fnv"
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
	logger := app.GetLogger()
	if err := godotenv.Load(); err != nil {
		logger.Error(fmt.Sprintf("Ошибка загрузки конфигурации: %v", err))
		os.Exit(1)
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
		logger.Error(fmt.Sprintf("Ошибка подключения к redis: %v", redisStatus))
		os.Exit(1)
	}

	hasher := idgen.NewFNVIdGenerator(fnv.New64a())
	// store := storage.NewMemorySaver(hasher)
	store := storage.NewRedisStorage(redisConn, hasher, time.Duration(cfg.Redis_ttl)*time.Second)
	method := api.NewURLHandler(store, cfg.Port, logger)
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
		logger.Info(fmt.Sprintf("Запуск сервера на %v порту", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error(fmt.Sprintf("Ошибка запуска сервера: %v", err))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// store.WriteJson("url.json")

	logger.Info("Плавная остановка сервера...")

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error(fmt.Sprintf("Ошибка принудительной остановки сервера: %v", err))
		os.Exit(1)

	}
}
