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
// Like PostgresShowRepository, it satisfies both ShowFinder and ShowDetailFinder.
type fakeShowFinder struct {
	shows []model.Show
	err   error

	details   *model.ShowDetails // returned by FindByID for details.ID only
	detailErr error
}

func (f fakeShowFinder) FindAll(ctx context.Context) ([]model.Show, error) {
	return f.shows, f.err
}

func (f fakeShowFinder) FindByID(ctx context.Context, id int) (*model.ShowDetails, error) {
	if f.detailErr != nil {
		return nil, f.detailErr
	}
	if f.details == nil || f.details.ID != id {
		return nil, model.ErrShowNotFound
	}
	return f.details, nil
}

// send passes a request through the real routes and returns the response.
func send(finder fakeShowFinder, method, path string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	RegisterRoutes(mux, usecase.NewGetShows(finder), usecase.NewGetShow(finder))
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

// errorCode returns the "code" of a JSON error response, or fails the test.
func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	var body map[string]map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body, err)
	}
	if body["error"]["message"] == "" {
		t.Error("error message is empty")
	}
	return body["error"]["code"]
}

func TestGetShow(t *testing.T) {
	finder := fakeShowFinder{details: &model.ShowDetails{
		ID:         1,
		Name:       "Rock Night",
		StartTime:  time.Date(2027, time.March, 12, 19, 30, 0, 0, time.UTC),
		Performers: []model.Performer{{Name: "Luna", Type: "singer"}},
		Hall:       model.Hall{Name: "Olympia", Address: "28 boulevard des Capucines"},
		Zones: []model.Zone{
			{ID: 3, Name: "Pit", Type: model.ZoneStanding, Capacity: 50, PriceCents: 3500},
		},
	}}
	rec := send(finder, http.MethodGet, "/v1/shows/1")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	// The show itself, not wrapped: {"id": 1, ...}. Decoded into a map to
	// check the real JSON names, as in TestListShows.
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	want := map[string]any{
		"id":         float64(1),
		"name":       "Rock Night",
		"start_time": "2027-03-12T19:30:00Z",
		"performers": []any{map[string]any{"name": "Luna", "type": "singer"}},
		"hall":       map[string]any{"name": "Olympia", "address": "28 boulevard des Capucines"},
		"zones": []any{map[string]any{
			"id": float64(3), "name": "Pit", "type": "standing",
			"capacity": float64(50), "price_cents": float64(3500),
		}},
	}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v\nwant   %v", body, want)
	}
}

func TestGetShowInvalidID(t *testing.T) {
	for _, id := range []string{"abc", "1.5", "1e3", "99999999999999999999"} {
		rec := send(fakeShowFinder{}, http.MethodGet, "/v1/shows/"+id)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("id %q: status = %d, want %d", id, rec.Code, http.StatusBadRequest)
			continue
		}
		if got := errorCode(t, rec); got != "invalid_show_id" {
			t.Errorf("id %q: error code = %q, want invalid_show_id", id, got)
		}
	}
}

func TestGetShowNotFound(t *testing.T) {
	// The use case wraps the error with %w: the handler must use errors.Is.
	rec := send(fakeShowFinder{}, http.MethodGet, "/v1/shows/999")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if got := errorCode(t, rec); got != "show_not_found" {
		t.Errorf("error code = %q, want show_not_found", got)
	}
}

func TestGetShowFailure(t *testing.T) {
	finder := fakeShowFinder{detailErr: errors.New("secret database detail")}
	rec := send(finder, http.MethodGet, "/v1/shows/1")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if got := errorCode(t, rec); got != "internal_error" {
		t.Errorf("error code = %q, want internal_error", got)
	}
	if strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("response leaks the internal error: %s", rec.Body)
	}
}

func TestGetShowWrongMethod(t *testing.T) {
	rec := send(fakeShowFinder{}, http.MethodDelete, "/v1/shows/1")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
		t.Errorf("Allow = %q, want %q", got, "GET, HEAD")
	}
	if got := errorCode(t, rec); got != "method_not_allowed" {
		t.Errorf("error code = %q, want method_not_allowed", got)
	}
}
