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

func (u *urlAPI) UrlForm(w http.ResponseWriter, r *http.Request) {
	var url domain.Url
	err := json.NewDecoder(r.Body).Decode(&url)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	id, err := u.storage.Save(r.Context(), url)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, "http://localhost:%v/%v", u.port, id)
}

func (u *urlAPI) UrlRedirect(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	url, err := u.storage.FindById(r.Context(), idStr)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	http.Redirect(w, r, url.Url, http.StatusFound)
	fmt.Fprintf(w, "ответ: %v", idStr)
}
