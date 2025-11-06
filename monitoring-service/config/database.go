package config

import (
	"fmt"
	"log"
	"os"

	"monitoring-service/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Variable global para la conexión a la base de datos
var DB *gorm.DB

// ConnectDatabase establece la conexión con PostgreSQL
func ConnectDatabase() {
	// Leer variables de entorno
	dbHost := os.Getenv("DB_HOST")         // postgres-monitoring
	dbPort := os.Getenv("DB_PORT")         // 5432
	dbUser := os.Getenv("DB_USER")         // postgres
	dbPassword := os.Getenv("DB_PASSWORD") // postgres123
	dbName := os.Getenv("DB_NAME")         // monitoring_db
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

	// AutoMigrate: crea las 3 tablas si no existen
	// IMPORTANTE: Este servicio gestiona 3 tablas
	log.Println("Running database migrations...")
	err = database.AutoMigrate(
		&models.DemonVictim{}, // Relación Demon-Victim
		&models.Report{},      // Reportes de demons sobre víctimas
		&models.Reward{},      // Rewards/Punishments dados por Andrei
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database migrations completed successfully")

	// Asignar la conexión a la variable global
	DB = database
}
