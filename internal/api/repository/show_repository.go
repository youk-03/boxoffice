// Package repository gives access to the stored data of the api.
package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/youk-03/boxoffice/internal/api/model"
)

type PostgresShowRepository struct {
	db *sql.DB
}

func NewPostgresShowRepository(db *sql.DB) *PostgresShowRepository {
	return &PostgresShowRepository{db: db}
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
