package models

import (
	"time"

	"gorm.io/gorm"
)

// DemonVictim representa la relación entre un Demon y un Network Admin (víctima)
// NO tiene Foreign Keys porque users está en otra base de datos (auth_db)
type DemonVictim struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	DemonID   uint           `json:"demon_id" gorm:"not null"`  // Referencia a users.id (sin FK)
	VictimID  uint           `json:"victim_id" gorm:"not null"` // Referencia a users.id (sin FK)
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// AssignVictimRequest es la estructura para asignar una víctima
type AssignVictimRequest struct {
	VictimID uint `json:"victim_id" binding:"required"`
}
