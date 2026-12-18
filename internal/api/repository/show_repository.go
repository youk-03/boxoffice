// Package repository gives access to the stored data of the api.
package repository

import "github.com/youk-03/boxoffice/internal/api/model"

type MemoryShowRepository struct{}

func NewMemoryShowRepository() *MemoryShowRepository {
	return &MemoryShowRepository{}
}

func (r *MemoryShowRepository) FindAll() ([]model.Show, error) {
	return model.HardcodedShows, nil
}
