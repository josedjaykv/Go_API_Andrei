package config

import (
	"fmt"
	"log"
	"os"

	"content-service/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Variable global para la conexión a la base de datos
var DB *gorm.DB

// ConnectDatabase establece la conexión con PostgreSQL
func ConnectDatabase() {
	// Leer variables de entorno
	dbHost := os.Getenv("DB_HOST")         // postgres-content
	dbPort := os.Getenv("DB_PORT")         // 5432
	dbUser := os.Getenv("DB_USER")         // postgres
	dbPassword := os.Getenv("DB_PASSWORD") // postgres123
	dbName := os.Getenv("DB_NAME")         // content_db
	sslMode := os.Getenv("DB_SSLMODE")     // disable

	// Construir el DSN
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		dbHost, dbPort, dbUser, dbPassword, dbName, sslMode)

	log.Println("Attempting database connection with DSN:", fmt.Sprintf("host=%s port=%s dbname=%s", dbHost, dbPort, dbName))

	// Conectar a PostgreSQL
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connection established")

	// AutoMigrate: crea la tabla 'posts' si no existe
	log.Println("Running database migrations...")
	err = database.AutoMigrate(
		&models.Post{}, // Solo migra la tabla de posts
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database migrations completed successfully")

	// Asignar la conexión a la variable global
	DB = database
}
