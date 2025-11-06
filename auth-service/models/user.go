package models

import (
	"time"

	"gorm.io/gorm"
)

// UserRole define los tipos de roles disponibles
type UserRole string

const (
	RoleAndrei       UserRole = "andrei"
	RoleDemon        UserRole = "demon"
	RoleNetworkAdmin UserRole = "network_admin"
)

// User representa un usuario en el sistema
// IMPORTANTE: Este modelo NO tiene relaciones con Posts, Reports, Rewards
// porque esas tablas están en otros microservicios (content-service, monitoring-service)
type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Username  string         `json:"username" gorm:"unique;not null"`
	Email     string         `json:"email" gorm:"unique;not null"`
	Password  string         `json:"-" gorm:"not null"` // json:"-" no expone el password en JSON
	Role      UserRole       `json:"role" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"` // Soft delete
}

// UserRegistration es la estructura para el request de registro
type UserRegistration struct {
	Username string   `json:"username" binding:"required"`
	Email    string   `json:"email" binding:"required,email"`
	Password string   `json:"password" binding:"required,min=6"`
	Role     UserRole `json:"role" binding:"required"`
}

// UserLogin es la estructura para el request de login
type UserLogin struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// UserResponse es la estructura para enviar info del usuario (sin password)
type UserResponse struct {
	ID        uint      `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      UserRole  `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

// ToResponse convierte un User a UserResponse (elimina datos sensibles)
func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		Role:      u.Role,
		CreatedAt: u.CreatedAt,
	}
}
