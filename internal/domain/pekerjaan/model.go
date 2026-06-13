package pekerjaan

import "time"

// Pekerjaan mewakili entitas data di database maupun output API
type Pekerjaan struct {
	ID        int       `json:"id"`
	Judul     string    `json:"judul"`
	Area      string    `json:"area"`
	CreatedAt time.Time `json:"created_at"`
}
