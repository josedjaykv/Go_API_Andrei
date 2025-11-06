package main

import (
	"log"
	"os"

	"auth-service/config"
	"auth-service/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Cargar variables de entorno desde .env (opcional, para desarrollo local)
	// En Docker, las variables vienen del docker-compose.yml
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables from Docker")
	}

	// Conectar a la base de datos auth_db
	log.Println("Connecting to auth_db...")
	config.ConnectDatabase()
	log.Println("Database connected successfully")

	// Crear el router de Gin
	r := gin.Default()

	// Configurar CORS (Cross-Origin Resource Sharing)
	// Permite que el frontend y otros servicios puedan llamar a esta API
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-User-ID, X-User-Role, X-User-Email")

		// Manejar preflight requests (OPTIONS)
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Configurar las rutas del servicio
	routes.SetupRoutes(r)

	// Obtener el puerto desde variable de entorno o usar default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	// Iniciar el servidor
	log.Printf("Auth Service starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
