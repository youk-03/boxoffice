// Package repository gives access to the stored data of the api.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/youk-03/boxoffice/internal/api/model"
)

type PostgresShowRepository struct {
	db *sql.DB
}

func NewPostgresShowRepository(db *sql.DB) *PostgresShowRepository {
	return &PostgresShowRepository{db: db}
}

// FindByID returns one show with its performers, hall and priced zones, or
// model.ErrShowNotFound if no show has this id.
func (r *PostgresShowRepository) FindByID(ctx context.Context, id int) (*model.ShowDetails, error) {
	var sd model.ShowDetails
	err := r.db.QueryRowContext(ctx, `
	SELECT s.id, s.name, s.start_time, h.name, h.address
	FROM show s JOIN hall h ON s.hall_id = h.id
	WHERE s.id = $1
	`, id).Scan(&sd.ID, &sd.Name, &sd.StartTime, &sd.Hall.Name, &sd.Hall.Address)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrShowNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query show %d details: %w", id, err)
	}

	sd.StartTime = sd.StartTime.UTC()

	if sd.Performers, err = r.findPerformers(ctx, id); err != nil {
		return nil, err
	}
	if sd.Zones, err = r.findZones(ctx, id); err != nil {
		return nil, err
	}
	return &sd, nil
}

// findPerformers returns the performers of one show, sorted by name.
func (r *PostgresShowRepository) findPerformers(ctx context.Context, showID int) ([]model.Performer, error) {
	queryPerformer := `SELECT p.name, p.performance_type
	FROM performer p JOIN show_performer sp ON sp.performer_id = p.id
	WHERE sp.show_id = $1
	ORDER BY p.name ASC`

	rows, err := r.db.QueryContext(ctx, queryPerformer, showID)
	if err != nil {
		return nil, fmt.Errorf("query performers of show %d: %w", showID, err)
	}
	defer rows.Close()

	performers := []model.Performer{} // not nil, so the JSON is [] and not null
	for rows.Next() {
		var p model.Performer
		if err := rows.Scan(&p.Name, &p.Type); err != nil {
			return nil, fmt.Errorf("scan performer: %w", err)
		}
		performers = append(performers, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read performers: %w", err)
	}
	return performers, nil
}

// findZones returns the zones sold for one show, with their price.
func (r *PostgresShowRepository) findZones(ctx context.Context, showID int) ([]model.Zone, error) {
	queryZone := `SELECT z.id, z.name, z.type, z.capacity, zp.price_cents
	FROM zone z JOIN zone_price zp ON z.id = zp.zone_id
	WHERE zp.show_id = $1
	ORDER BY z.id`

	rows, err := r.db.QueryContext(ctx, queryZone, showID)
	if err != nil {
		return nil, fmt.Errorf("query zones of show %d: %w", showID, err)
	}
	defer rows.Close()

	zones := []model.Zone{} // not nil, so the JSON is [] and not null
	for rows.Next() {
		var z model.Zone
		if err := rows.Scan(&z.ID, &z.Name, &z.Type, &z.Capacity, &z.PriceCents); err != nil {
			return nil, fmt.Errorf("scan zone: %w", err)
		}
		zones = append(zones, z)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read zones: %w", err)
	}
	return zones, nil
}

// FindAll returns every show with its hall and performers, earliest first.
func (r *PostgresShowRepository) FindAll(ctx context.Context) ([]model.Show, error) {
	query := `SELECT s.id, s.name, s.start_time, h.name,
    COALESCE(array_agg(p.name ORDER BY p.name) FILTER (WHERE p.id IS NOT NULL), '{}')
	FROM show s
  	LEFT JOIN hall h ON h.id = s.hall_id
  	LEFT JOIN show_performer sp ON sp.show_id = s.id
  	LEFT JOIN performer p ON p.id = sp.performer_id
  	GROUP BY s.id, h.name
  	ORDER BY s.start_time;
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query shows: %w", err)
	}
	defer rows.Close() //read error are handled at rows.Err()

	shows := []model.Show{} // not nil, so the JSON is [] and not null
	for rows.Next() {
		var s model.Show
		if err := rows.Scan(&s.ID, &s.Name, &s.StartTime, &s.Hall, &s.Performers); err != nil {
			return nil, fmt.Errorf("scan shows: %w", err)
		}
		s.StartTime = s.StartTime.UTC()
		shows = append(shows, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read show: %w", err)
	}
	return shows, nil
}
