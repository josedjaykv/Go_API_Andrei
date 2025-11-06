package main

import (
	"log"
	"os"

	"monitoring-service/config"
	"monitoring-service/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Cargar variables de entorno
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables from Docker")
	}

	// Conectar a la base de datos monitoring_db
	log.Println("Connecting to monitoring_db...")
	config.ConnectDatabase()
	log.Println("Database connected successfully")

	// Crear el router de Gin
	r := gin.Default()

	// Configurar CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-User-ID, X-User-Role, X-User-Email, X-User-Username")

		// Manejar preflight requests
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Configurar las rutas del servicio
	routes.SetupRoutes(r)

	// Obtener el puerto desde variable de entorno
	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	// Iniciar el servidor
	log.Printf("Monitoring Service starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
