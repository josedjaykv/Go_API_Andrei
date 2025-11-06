package main

import (
	"log"
	"net/http"
	"os"

	"api-gateway/middleware"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Cargar variables de entorno
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables from Docker")
	}

	// Obtener URLs de los microservicios
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	contentServiceURL := os.Getenv("CONTENT_SERVICE_URL")
	monitoringServiceURL := os.Getenv("MONITORING_SERVICE_URL")

	log.Printf("Auth Service URL: %s", authServiceURL)
	log.Printf("Content Service URL: %s", contentServiceURL)
	log.Printf("Monitoring Service URL: %s", monitoringServiceURL)

	// Crear el router de Gin
	r := gin.Default()

	// Configurar CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Healthcheck del Gateway
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "api-gateway",
		})
	})

	// Grupo de rutas API v1
	api := r.Group("/api/v1")

	// ============================================
	// RUTAS PÚBLICAS (sin autenticación)
	// ============================================

	// Auth Service - Register y Login
	api.POST("/register", middleware.ProxyRequest(authServiceURL))
	api.POST("/login", middleware.ProxyRequest(authServiceURL))

	// Content Service - Feed público
	api.GET("/resistance", middleware.ProxyRequest(contentServiceURL))

	// ============================================
	// RUTAS PROTEGIDAS (requieren autenticación)
	// ============================================

	protected := api.Group("")
	protected.Use(middleware.AuthRequired())

	// --------------------------------------------
	// RUTAS DE ANDREI (solo admin)
	// --------------------------------------------
	andreiRoutes := protected.Group("/admin")
	andreiRoutes.Use(middleware.RequireRole("andrei"))
	{
		// Auth Service - Gestión de usuarios
		andreiRoutes.GET("/users", middleware.ProxyRequest(authServiceURL))
		andreiRoutes.GET("/users/:id", middleware.ProxyRequest(authServiceURL))
		andreiRoutes.DELETE("/users/:id", middleware.ProxyRequest(authServiceURL))

		// Content Service - Gestión de posts
		andreiRoutes.GET("/posts", middleware.ProxyRequest(contentServiceURL))
		andreiRoutes.DELETE("/posts/:id", middleware.ProxyRequest(contentServiceURL))
		andreiRoutes.POST("/posts", middleware.ProxyRequest(contentServiceURL))

		// Monitoring Service - Rewards y estadísticas
		andreiRoutes.POST("/rewards", middleware.ProxyRequest(monitoringServiceURL))
		andreiRoutes.GET("/stats", middleware.ProxyRequest(monitoringServiceURL))
		andreiRoutes.GET("/demons/ranking", middleware.ProxyRequest(monitoringServiceURL))
		andreiRoutes.GET("/reports", middleware.ProxyRequest(monitoringServiceURL))
		andreiRoutes.DELETE("/reports/:id", middleware.ProxyRequest(monitoringServiceURL))
	}

	// --------------------------------------------
	// RUTAS DE DEMONS
	// --------------------------------------------
	demonRoutes := protected.Group("/demons")
	demonRoutes.Use(middleware.RequireRole("demon"))
	{
		// Monitoring Service - Gestión de víctimas y reportes
		demonRoutes.GET("/available-network-admins", middleware.ProxyRequest(monitoringServiceURL))
		demonRoutes.POST("/victims", middleware.ProxyRequest(monitoringServiceURL))
		demonRoutes.GET("/victims", middleware.ProxyRequest(monitoringServiceURL))
		demonRoutes.POST("/reports", middleware.ProxyRequest(monitoringServiceURL))
		demonRoutes.GET("/reports", middleware.ProxyRequest(monitoringServiceURL))
		demonRoutes.PUT("/reports/:id", middleware.ProxyRequest(monitoringServiceURL))
		demonRoutes.GET("/stats", middleware.ProxyRequest(monitoringServiceURL))

		// Content Service - Crear posts
		demonRoutes.POST("/posts", middleware.ProxyRequest(contentServiceURL))
	}

	// --------------------------------------------
	// RUTAS DE NETWORK ADMINS
	// --------------------------------------------
	networkAdminRoutes := protected.Group("/network-admins")
	networkAdminRoutes.Use(middleware.RequireRole("network_admin"))
	{
		// Content Service - Crear posts anónimos
		networkAdminRoutes.POST("/posts/anonymous", middleware.ProxyRequest(contentServiceURL))
	}

	// --------------------------------------------
	// RUTAS GENERALES (cualquier usuario autenticado)
	// --------------------------------------------

	// Content Service - Ver posts
	protected.GET("/posts", middleware.ProxyRequest(contentServiceURL))
	protected.GET("/posts/:id", middleware.ProxyRequest(contentServiceURL))

	// ============================================
	// INICIAR SERVIDOR
	// ============================================

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("API Gateway starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
