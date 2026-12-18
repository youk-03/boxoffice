// Package handler answers the HTTP requests of the api.
package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/youk-03/boxoffice/internal/api/model"
	"github.com/youk-03/boxoffice/internal/api/usecase"
)

type ShowListResponse struct {
	Shows []model.Show `json:"shows"`
}

func listShowsHandler(getShows usecase.GetShows) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		shows, err := getShows.Execute(r.Context())
		if err != nil {
			log.Printf("list shows failed: %v", err)
			writeError(w, http.StatusInternalServerError, "internal_error", "Something went wrong")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(ShowListResponse{Shows: shows}); err != nil {
			log.Printf("list shows failed: %v", err)
		}
	}
}

// RegisterRoutes adds the api endpoints to mux.
func RegisterRoutes(mux *http.ServeMux, getShows usecase.GetShows) {
	mux.HandleFunc("GET /v1/shows", listShowsHandler(getShows))
	mux.HandleFunc("/v1/shows", showsMethodNotAllowed)
}

// showsMethodNotAllowed answers every method that has no route on /v1/shows.
func showsMethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Allow", "GET, HEAD")
	writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET is allowed on this URL")
}
