package pekerjaan

import (
	"database/sql"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// FetchAll mengambil data pekerjaan dari database (MOCK DATA)
func (r *Repository) FetchAll() ([]Pekerjaan, error) {
	// Dummy data untuk simulasi database query demi mematuhi prinsip KISS
	mockData := []Pekerjaan{
		{ID: 1, Judul: "Senior Backend Developer (Go)", Area: "Jakarta/Remote", CreatedAt: time.Now()},
		{ID: 2, Judul: "Fullstack Engineer", Area: "Surabaya", CreatedAt: time.Now()},
		{ID: 3, Judul: "DevOps Specialist", Area: "Bandung", CreatedAt: time.Now()},
	}
	return mockData, nil
}
