package models

import (
	"time"

	"gorm.io/gorm"
)

// Report representa un reporte creado por un Demon sobre una víctima
type Report struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	DemonID     uint           `json:"demon_id" gorm:"not null"`  // Referencia a users.id (sin FK)
	VictimID    uint           `json:"victim_id" gorm:"not null"` // Referencia a users.id (sin FK)
	Title       string         `json:"title" gorm:"not null"`
	Description string         `json:"description" gorm:"not null"`
	Status      string         `json:"status" gorm:"default:'pending'"` // pending, approved, rejected
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// ReportCreate es la estructura para crear un nuevo reporte
type ReportCreate struct {
	VictimID    uint   `json:"victim_id" binding:"required"`
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
}

// ReportUpdateStatus es la estructura para actualizar el status de un reporte
type ReportUpdateStatus struct {
	Status string `json:"status" binding:"required"` // pending, approved, rejected
}
