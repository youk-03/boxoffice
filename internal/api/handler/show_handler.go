// Package handler answers the HTTP requests of the api.
package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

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

// getShowHandler answers GET /v1/shows/{id} with one show's details.
func getShowHandler(getShow usecase.GetShow) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_show_id", "Invalid show ID")
			return
		}
		show, err := getShow.Execute(r.Context(), id)

		if errors.Is(err, model.ErrShowNotFound) {
			writeError(w, http.StatusNotFound, "show_not_found", "Show not found")
			return
		}
		if err != nil {
			log.Printf("get show %d failed: %v", id, err)
			writeError(w, http.StatusInternalServerError, "internal_error", "Something went wrong")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(show); err != nil {
			log.Printf("get show %d failed: %v", id, err)
		}
	}
}

// RegisterRoutes adds the api endpoints to mux.
func RegisterRoutes(mux *http.ServeMux, getShows usecase.GetShows, getShow usecase.GetShow) {
	mux.HandleFunc("GET /v1/shows", listShowsHandler(getShows))
	mux.HandleFunc("/v1/shows", showsMethodNotAllowed)
	mux.HandleFunc("GET /v1/shows/{id}", getShowHandler(getShow))
	mux.HandleFunc("/v1/shows/{id}", showsMethodNotAllowed)
}

// showsMethodNotAllowed answers every method that has no route on /v1/shows
// and /v1/shows/{id}.
func showsMethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Allow", "GET, HEAD")
	writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET is allowed on this URL")
}
