package repository

import (
	"database/sql"
	"errors"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/youk-03/boxoffice/internal/api/model"
)

// openTestDB connects to the database of BOXOFFICE_TEST_DATABASE_URL, or skips
// the test. The tests read the sample data of db/init/90_seed.sql.
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	url := os.Getenv("BOXOFFICE_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("BOXOFFICE_TEST_DATABASE_URL is not set")
	}
	db, err := OpenPostgres(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestFindAll(t *testing.T) {
	db := openTestDB(t)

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

func TestFindByID(t *testing.T) {
	repo := NewPostgresShowRepository(openTestDB(t))
	olympia := model.Hall{Name: "Olympia", Address: "28 boulevard des Capucines, 75009 Paris"}
	pit := model.Zone{ID: 3, Name: "Pit", Type: model.ZoneStanding, Capacity: 50}

	tests := []struct {
		name string
		id   int
		want model.ShowDetails
	}{
		{
			name: "performers and zones, sorted",
			id:   1,
			want: model.ShowDetails{
				ID:        1,
				Name:      "Rock Night",
				StartTime: time.Date(2027, time.March, 12, 19, 30, 0, 0, time.UTC),
				Performers: []model.Performer{
					{Name: "Luna", Type: "singer"},
					{Name: "The Foxes", Type: "band"},
				},
				Hall: olympia,
				Zones: []model.Zone{
					{ID: 1, Name: "Orchestra", Type: model.ZoneSeated, Capacity: 20, PriceCents: 6500},
					{ID: 2, Name: "Balcony", Type: model.ZoneSeated, Capacity: 10, PriceCents: 4500},
					{ID: 3, Name: "Pit", Type: model.ZoneStanding, Capacity: 50, PriceCents: 3500},
				},
			},
		},
		{
			// No performers, and only one of the three Olympia zones is sold.
			name: "no performers, some zones",
			id:   3,
			want: model.ShowDetails{
				ID:         3,
				Name:       "Open Mic",
				StartTime:  time.Date(2027, time.May, 1, 20, 0, 0, 0, time.UTC),
				Performers: []model.Performer{}, // [] in JSON, not null
				Hall:       olympia,
				Zones:      []model.Zone{withPrice(pit, 1000)},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.FindByID(t.Context(), tt.id)
			if err != nil {
				t.Fatalf("FindByID(%d): %v", tt.id, err)
			}
			if !reflect.DeepEqual(*got, tt.want) {
				t.Errorf("FindByID(%d):\n got %#v\nwant %#v", tt.id, *got, tt.want)
			}
		})
	}
}

func TestFindByIDNotFound(t *testing.T) {
	repo := NewPostgresShowRepository(openTestDB(t))

	for _, id := range []int{999, 0, -5} {
		got, err := repo.FindByID(t.Context(), id)
		if !errors.Is(err, model.ErrShowNotFound) {
			t.Errorf("FindByID(%d) error = %v, want model.ErrShowNotFound", id, err)
		}
		if got != nil {
			t.Errorf("FindByID(%d) = %+v, want nil", id, got)
		}
	}
}

func withPrice(z model.Zone, priceCents int) model.Zone {
	z.PriceCents = priceCents
	return z
}
