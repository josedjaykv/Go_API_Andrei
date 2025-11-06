package models

import (
	"time"

	"gorm.io/gorm"
)

// RewardType define los tipos de recompensas
type RewardType string

const (
	RewardTypeReward     RewardType = "reward"
	RewardTypePunishment RewardType = "punishment"
)

// Reward representa una recompensa o castigo dado por Andrei a un Demon
type Reward struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	DemonID     uint           `json:"demon_id" gorm:"not null"` // Referencia a users.id (sin FK)
	Type        RewardType     `json:"type" gorm:"not null"`
	Title       string         `json:"title" gorm:"not null"`
	Description string         `json:"description" gorm:"not null"`
	Points      int            `json:"points" gorm:"default:0"` // Puede ser positivo o negativo
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// RewardCreate es la estructura para crear un reward/punishment
type RewardCreate struct {
	DemonID     uint       `json:"demon_id" binding:"required"`
	Type        RewardType `json:"type" binding:"required"`
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description" binding:"required"`
	Points      int        `json:"points"`
}
