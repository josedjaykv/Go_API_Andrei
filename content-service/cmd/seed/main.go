package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Post modelo simplificado para el seeder
type Post struct {
	ID             uint   `gorm:"primaryKey"`
	Title          string `gorm:"not null"`
	Body           string `gorm:"not null"`
	Media          string
	AuthorID       *uint
	AuthorUsername string
	AuthorRole     string
	Anonymous      bool `gorm:"default:false"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func main() {
	log.Println("Starting Content Service Seeder...")

	// Esperar un poco
	time.Sleep(8 * time.Second) // Espera más tiempo para que auth seeder termine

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

	// IDs de usuarios (asumiendo que auth seeder ya los creó)
	andreiID := uint(1)
	demon1ID := uint(2)

	// Posts a crear
	posts := []Post{
		// Post de Andrei
		{
			Title:          "Welcome to The Resistance",
			Body:           "This is the official announcement channel. Stay vigilant, stay connected.",
			AuthorID:       &andreiID,
			AuthorUsername: "andrei",
			AuthorRole:     "andrei",
			Anonymous:      false,
		},
		// Post de Demon
		{
			Title:          "Surveillance Report #001",
			Body:           "Monitoring activities have increased in Sector 7. All demons report to your designated areas.",
			AuthorID:       &demon1ID,
			AuthorUsername: "demon1",
			AuthorRole:     "demon",
			Anonymous:      false,
		},
		// Post anónimo (Network Admin)
		{
			Title:     "Anonymous Tip",
			Body:      "I've seen unusual activity near the central hub. Be careful out there.",
			AuthorID:  nil,
			Anonymous: true,
		},
		// Más posts de ejemplo
		{
			Title:          "Security Update",
			Body:           "New encryption protocols have been implemented. Update your clients immediately.",
			AuthorID:       &andreiID,
			AuthorUsername: "andrei",
			AuthorRole:     "andrei",
			Anonymous:      false,
		},
		{
			Title:     "Help Needed",
			Body:      "Does anyone know how to bypass the new monitoring systems? Reply if you can help.",
			AuthorID:  nil,
			Anonymous: true,
		},
	}

	// Crear posts uno por uno
	for i, post := range posts {
		// Verificar si ya existe un post similar
		var existing Post
		result := db.Where("title = ?", post.Title).First(&existing)

		if result.Error == gorm.ErrRecordNotFound {
			// No existe, crear
			if err := db.Create(&post).Error; err != nil {
				log.Printf("❌ Failed to create post #%d: %v", i+1, err)
			} else {
				author := "Anonymous"
				if !post.Anonymous && post.AuthorUsername != "" {
					author = post.AuthorUsername
				}
				log.Printf("✅ Created post: \"%s\" by %s", post.Title, author)
			}
		} else {
			log.Printf("⏭️  Post \"%s\" already exists, skipping", post.Title)
		}
	}

	log.Println("\n===========================================")
	log.Println("Content Service Seeder completed!")
	log.Println("===========================================")
	log.Printf("Created %d sample posts\n", len(posts))
	log.Println("===========================================\n")
}
