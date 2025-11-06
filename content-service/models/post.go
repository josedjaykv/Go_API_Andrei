package models

import (
	"time"

	"gorm.io/gorm"
)

// Post representa un post/publicación en el sistema
// IMPORTANTE: Incluye author_username y author_role (desnormalización)
// para evitar llamadas a Auth Service al mostrar el feed
type Post struct {
	ID    uint   `json:"id" gorm:"primaryKey"`
	Title string `json:"title" gorm:"not null"`
	Body  string `json:"body" gorm:"not null"`
	Media string `json:"media,omitempty"`

	// Referencia al autor (sin Foreign Key porque está en otra BD)
	AuthorID *uint `json:"author_id,omitempty"`

	// DESNORMALIZACIÓN: Datos del autor duplicados
	AuthorUsername string `json:"author_username,omitempty"` // ← NUEVO
	AuthorRole     string `json:"author_role,omitempty"`     // ← NUEVO

	// Flag para posts anónimos
	Anonymous bool `json:"anonymous" gorm:"default:false"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// PostCreate es la estructura para crear un nuevo post
type PostCreate struct {
	Title string `json:"title" binding:"required"`
	Body  string `json:"body" binding:"required"`
	Media string `json:"media,omitempty"`
}

// PostResponse es la estructura para enviar un post al cliente
type PostResponse struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Media     string    `json:"media,omitempty"`
	Author    string    `json:"author"` // Puede ser username o "Anonymous"
	Anonymous bool      `json:"anonymous"`
	CreatedAt time.Time `json:"created_at"`
}

// ToResponse convierte un Post a PostResponse
func (p *Post) ToResponse() PostResponse {
	author := "Unknown"

	if p.Anonymous {
		author = "Anonymous"
	} else if p.AuthorUsername != "" {
		author = p.AuthorUsername
	}

	return PostResponse{
		ID:        p.ID,
		Title:     p.Title,
		Body:      p.Body,
		Media:     p.Media,
		Author:    author,
		Anonymous: p.Anonymous,
		CreatedAt: p.CreatedAt,
	}
}
