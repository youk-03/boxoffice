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

type ShowDetailFinder interface {
	FindByID(ctx context.Context, id int) (*model.ShowDetails, error)
}

type GetShows struct {
	showFinder ShowFinder
}

type GetShow struct {
	showDetailFinder ShowDetailFinder
}

func NewGetShows(showFinder ShowFinder) GetShows {
	return GetShows{showFinder: showFinder}
}

func NewGetShow(showDetailFinder ShowDetailFinder) GetShow {
	return GetShow{showDetailFinder: showDetailFinder}
}

func (g GetShows) Execute(ctx context.Context) ([]model.Show, error) {
	shows, err := g.showFinder.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("find all shows failed: %w", err)
	}
	return shows, nil
}

func (g GetShow) Execute(ctx context.Context, id int) (*model.ShowDetails, error) {
	show, err := g.showDetailFinder.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find show by id failed: %w", err)
	}
	return show, nil
}
