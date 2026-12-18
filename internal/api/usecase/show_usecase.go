// Package usecase holds the business logic of the api. It knows nothing about
// HTTP or the database.
package usecase

import (
	"context"
	"fmt"

	"github.com/youk-03/boxoffice/internal/api/model"
)

type ShowFinder interface {
	FindAll(ctx context.Context) ([]model.Show, error)
}

type GetShows struct {
	showFinder ShowFinder
}

func NewGetShows(showFinder ShowFinder) GetShows {
	return GetShows{showFinder: showFinder}
}

func (g GetShows) Execute(ctx context.Context) ([]model.Show, error) {
	shows, err := g.showFinder.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("find all shows failed: %w", err)
	}
	return shows, nil
}
