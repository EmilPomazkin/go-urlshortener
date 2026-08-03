package api

import (
	"encoding/json"
	"fmt"
	"gitGo/domain"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type urlAPI struct {
	storage domain.UrlStorage
	port    string
	logger  *slog.Logger
}

func NewURLHandler(storage domain.UrlStorage, port string, logger *slog.Logger) *urlAPI {
	return &urlAPI{
		storage: storage,
		port:    port,
		logger:  logger,
	}
}

func (u *urlAPI) sendError(w http.ResponseWriter, err error, statusCode int) {
	if statusCode == 0 {
		statusCode = http.StatusBadRequest
	}
	data := map[string]interface{}{
		"error": err.Error(),
	}
	w.Header().Set("Content-Type", "application/json")
	jsonData, err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), statusCode)
		u.logger.Error(fmt.Sprintf("ошибка ответ: %v", err))
		return
	}
	w.WriteHeader(statusCode)
	w.Write(jsonData)
}

func (u *urlAPI) UrlForm(w http.ResponseWriter, r *http.Request) {
	var rawUrl domain.Url
	logger := u.logger.With("method", "POST")
	err := json.NewDecoder(r.Body).Decode(&rawUrl)
	if err != nil {
		u.sendError(w, err, http.StatusInternalServerError)
		logger.Error(fmt.Sprintf("ошибка декодирования запроса: %v", err))
		return
	}
	defer r.Body.Close()
	if err := rawUrl.Validation(); err != nil {
		u.sendError(w, err, 0)
		logger.Warn(fmt.Sprintf("ошибка валидации: %v", err))
		return
	}
	id, err := u.storage.Save(r.Context(), rawUrl)
	if err != nil {
		u.sendError(w, err, 0)
		logger.Warn(fmt.Sprintf("ошибка сохранения: %v", err))
		return
	}
	logger.Info("Запрос отправлен", "url", rawUrl)
	fmt.Fprintf(w, "http://localhost:%v/%v", u.port, id)
}

func (u *urlAPI) UrlRedirect(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	logger := u.logger.With("method", "GET")
	rawUrl, err := u.storage.FindById(r.Context(), idStr)
	if err != nil {
		u.sendError(w, err, http.StatusNotFound)
		logger.Warn(fmt.Sprintf("неверная ссылка: %v", err))
		return
	}
	logger.Info("Редирект", "url", rawUrl, "id", idStr)
	http.Redirect(w, r, rawUrl.Url, http.StatusFound)
}
