package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// UserRole define los tipos de roles
type UserRole string

const (
	RoleAndrei       UserRole = "andrei"
	RoleDemon        UserRole = "demon"
	RoleNetworkAdmin UserRole = "network_admin"
)

// User modelo simplificado para el seeder
type User struct {
	ID        uint     `gorm:"primaryKey"`
	Username  string   `gorm:"unique;not null"`
	Email     string   `gorm:"unique;not null"`
	Password  string   `gorm:"not null"`
	Role      UserRole `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func main() {
	log.Println("Starting Auth Service Seeder...")

	// Esperar un poco para que la BD esté lista
	time.Sleep(5 * time.Second)

	// Conectar a la base de datos
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	log.Printf("Connecting to database: host=%s port=%s dbname=%s", dbHost, dbPort, dbName)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connected successfully")

	// Hashear password genérico
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("Failed to hash password:", err)
	}

	// Usuarios a crear
	users := []User{
		// ANDREI (Admin supremo)
		{
			Username: "andrei",
			Email:    "andrei@example.com",
			Password: string(hashedPassword),
			Role:     RoleAndrei,
		},
		// DEMONS
		{
			Username: "demon1",
			Email:    "demon1@example.com",
			Password: string(hashedPassword),
			Role:     RoleDemon,
		},
		{
			Username: "demon2",
			Email:    "demon2@example.com",
			Password: string(hashedPassword),
			Role:     RoleDemon,
		},
		{
			Username: "demon3",
			Email:    "demon3@example.com",
			Password: string(hashedPassword),
			Role:     RoleDemon,
		},
		// NETWORK ADMINS (Víctimas potenciales)
		{
			Username: "victim1",
			Email:    "victim1@example.com",
			Password: string(hashedPassword),
			Role:     RoleNetworkAdmin,
		},
		{
			Username: "victim2",
			Email:    "victim2@example.com",
			Password: string(hashedPassword),
			Role:     RoleNetworkAdmin,
		},
		{
			Username: "victim3",
			Email:    "victim3@example.com",
			Password: string(hashedPassword),
			Role:     RoleNetworkAdmin,
		},
		{
			Username: "victim4",
			Email:    "victim4@example.com",
			Password: string(hashedPassword),
			Role:     RoleNetworkAdmin,
		},
	}

	// Crear usuarios uno por uno
	for _, user := range users {
		// Verificar si ya existe
		var existing User
		result := db.Where("email = ?", user.Email).First(&existing)

		if result.Error == gorm.ErrRecordNotFound {
			// No existe, crear
			if err := db.Create(&user).Error; err != nil {
				log.Printf("❌ Failed to create user %s: %v", user.Email, err)
			} else {
				log.Printf("✅ Created user: %s (%s) - Role: %s", user.Username, user.Email, user.Role)
			}
		} else {
			log.Printf("⏭️  User %s already exists, skipping", user.Email)
		}
	}

	log.Println("\n===========================================")
	log.Println("Auth Service Seeder completed successfully!")
	log.Println("===========================================")
	log.Println("\nTest Credentials (all passwords: password123):")
	log.Println("  Andrei:        andrei@example.com")
	log.Println("  Demon 1:       demon1@example.com")
	log.Println("  Demon 2:       demon2@example.com")
	log.Println("  Demon 3:       demon3@example.com")
	log.Println("  Network Admin: victim1@example.com")
	log.Println("  Network Admin: victim2@example.com")
	log.Println("  Network Admin: victim3@example.com")
	log.Println("  Network Admin: victim4@example.com")
	log.Println("===========================================\n")
}
