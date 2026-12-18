// Package usecase holds the business logic of the api. It knows nothing about
// HTTP or the database.
package usecase

import (
	"fmt"

	"github.com/youk-03/boxoffice/internal/api/model"
)

type ShowFinder interface {
	FindAll() ([]model.Show, error)
}

type GetShows struct {
	showFinder ShowFinder
}

func NewGetShows(showFinder ShowFinder) GetShows {
	return GetShows{showFinder: showFinder}
}

func (g GetShows) Execute() ([]model.Show, error) {
	shows, err := g.showFinder.FindAll()
	if err != nil {
		return nil, fmt.Errorf("find all shows failed: %w", err)
	}
	return shows, nil
}
