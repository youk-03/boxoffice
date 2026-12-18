package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/youk-03/boxoffice/internal/api/model"
	"github.com/youk-03/boxoffice/internal/api/usecase"
)

// fakeShowFinder replaces the repository, so each test chooses what it returns.
type fakeShowFinder struct {
	shows []model.Show
	err   error
}

func (f fakeShowFinder) FindAll(ctx context.Context) ([]model.Show, error) {
	return f.shows, f.err
}

// send passes a request through the real routes and returns the response.
func send(finder usecase.ShowFinder, method, path string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	RegisterRoutes(mux, usecase.NewGetShows(finder))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestListShows(t *testing.T) {
	finder := fakeShowFinder{shows: []model.Show{{
		ID:         1,
		Name:       "Rock Night",
		StartTime:  time.Date(2027, time.March, 12, 19, 30, 0, 0, time.UTC),
		Performers: []string{"The Foxes", "Luna"},
		Hall:       "Olympia",
	}}}
	rec := send(finder, http.MethodGet, "/v1/shows")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	// Decode into maps, not into our structs, to check the real JSON names.
	var body map[string][]map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	shows := body["shows"]
	if len(shows) != 1 {
		t.Fatalf("got %d shows, want 1", len(shows))
	}
	want := map[string]any{
		"id":         float64(1), // JSON numbers decode to float64
		"name":       "Rock Night",
		"start_time": "2027-03-12T19:30:00Z",
		"performers": []any{"The Foxes", "Luna"},
		"hall":       "Olympia",
	}
	if !reflect.DeepEqual(shows[0], want) {
		t.Errorf("first show = %v, want %v", shows[0], want)
	}
}

func TestListShowsFailure(t *testing.T) {
	finder := fakeShowFinder{err: errors.New("secret database detail")}
	rec := send(finder, http.MethodGet, "/v1/shows")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	var body map[string]map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body, err)
	}
	if got := body["error"]["code"]; got != "internal_error" {
		t.Errorf("error code = %q, want internal_error", got)
	}
	if strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("response leaks the internal error: %s", rec.Body)
	}
}

func TestShowsWrongMethod(t *testing.T) {
	rec := send(fakeShowFinder{}, http.MethodPost, "/v1/shows")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
		t.Errorf("Allow = %q, want %q", got, "GET, HEAD")
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	var body map[string]map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body, err)
	}
	if got := body["error"]["code"]; got != "method_not_allowed" {
		t.Errorf("error code = %q, want method_not_allowed", got)
	}
	if body["error"]["message"] == "" {
		t.Error("error message is empty")
	}
}
