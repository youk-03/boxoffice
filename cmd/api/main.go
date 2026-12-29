// Command api serves the public REST API of Boxoffice.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/youk-03/boxoffice/internal/api/handler"
	"github.com/youk-03/boxoffice/internal/api/repository"
	"github.com/youk-03/boxoffice/internal/api/usecase"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("api stopped: %v", err)
	}
}

// run holds the real work, because log.Fatal in main would skip the defers.
func run() error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is not set (see README.md)")
	}
	db, err := repository.OpenPostgres(context.Background(), databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	showRepository := repository.NewPostgresShowRepository(db)
	getShows := usecase.NewGetShows(showRepository)
	getShow := usecase.NewGetShow(showRepository)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux, getShows, getShow)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("api listening on %s", server.Addr)
	return server.ListenAndServe()
}
