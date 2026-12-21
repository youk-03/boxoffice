package repository

import (
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/youk-03/boxoffice/internal/api/model"
)

// TestFindAll reads the sample data of db/init/90_seed.sql from a real database.
func TestFindAll(t *testing.T) {
	url := os.Getenv("BOXOFFICE_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("BOXOFFICE_TEST_DATABASE_URL is not set")
	}
	db, err := OpenPostgres(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	got, err := NewPostgresShowRepository(db).FindAll(t.Context())
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}

	// DeepEqual sees a nil slice and an empty slice as different, and compares
	// time zones too: Performers must be [] (not nil) and times must be in UTC.
	want := []model.Show{
		{
			ID:         1,
			Name:       "Rock Night",
			StartTime:  time.Date(2027, time.March, 12, 19, 30, 0, 0, time.UTC),
			Performers: []string{"Luna", "The Foxes"},
			Hall:       "Olympia",
		},
		{
			ID:         2,
			Name:       "Jazz Evening",
			StartTime:  time.Date(2027, time.April, 3, 18, 0, 0, 0, time.UTC),
			Performers: []string{"Luna"},
			Hall:       "Le Trianon",
		},
		{
			ID:         3,
			Name:       "Open Mic",
			StartTime:  time.Date(2027, time.May, 1, 20, 0, 0, 0, time.UTC),
			Performers: []string{},
			Hall:       "Olympia",
		},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d shows, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("show %d:\n got %#v\nwant %#v", i, got[i], want[i])
		}
	}
}
