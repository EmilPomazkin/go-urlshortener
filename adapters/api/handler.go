package api

import (
	"encoding/json"
	"fmt"
	"gitGo/domain"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type urlAPI struct {
	storage domain.UrlStorage
	port    string
}

func NewURLHandler(storage domain.UrlStorage, port string) *urlAPI {
	return &urlAPI{
		storage: storage,
		port:    port,
	}
}

func sendError(w http.ResponseWriter, err error, statusCode int) {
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
		return
	}
	w.WriteHeader(statusCode)
	w.Write(jsonData)
}

func (u *urlAPI) UrlForm(w http.ResponseWriter, r *http.Request) {
	var rawUrl domain.Url
	err := json.NewDecoder(r.Body).Decode(&rawUrl)
	if err != nil {
		sendError(w, err, http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()
	if err := rawUrl.Validation(); err != nil {
		sendError(w, err, 0)
		return
	}
	id, err := u.storage.Save(r.Context(), rawUrl)
	if err != nil {
		sendError(w, err, 0)
		return
	}

	fmt.Fprintf(w, "http://localhost:%v/%v", u.port, id)
}

func (u *urlAPI) UrlRedirect(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	rawUrl, err := u.storage.FindById(r.Context(), idStr)
	if err != nil {
		sendError(w, err, http.StatusNotFound)
		return
	}
	http.Redirect(w, r, rawUrl.Url, http.StatusFound)
	fmt.Fprintf(w, "ответ: %v", idStr)
}
