package app

import (
	"log/slog"
	"os"
	"time"
)

func GetLogger() *slog.Logger {
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		panic(err) // или логируем ошибку
	}

	opts := &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				t := a.Value.Time()
				// Конвертируем в нужную таймзону
				t = t.In(loc)
				return slog.String("time", t.Format("2006-01-02T15:04:05.000"))
			}
			return a
		},
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	return logger
}
