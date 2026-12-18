// Command api serves the public REST API of Boxoffice.
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/youk-03/boxoffice/internal/api/handler"
	"github.com/youk-03/boxoffice/internal/api/repository"
	"github.com/youk-03/boxoffice/internal/api/usecase"
)

func main() {
	showRepository := repository.NewMemoryShowRepository()
	getShows := usecase.NewGetShows(showRepository)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux, getShows)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("api listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("api stopped: %v", err)
	}
}
