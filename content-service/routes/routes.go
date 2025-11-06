package routes

import (
	"content-service/controllers"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configura todas las rutas del Content Service
func SetupRoutes(r *gin.Engine) {
	// Grupo de rutas API v1
	api := r.Group("/api/v1")

	// ============================================
	// RUTAS PÚBLICAS (sin autenticación)
	// ============================================

	// Feed público de posts (The Resistance)
	api.GET("/resistance", controllers.GetResistancePage)

	// Healthcheck
	api.GET("/health", controllers.HealthCheck)

	// ============================================
	// RUTAS PROTEGIDAS
	// ============================================
	// La autorización (verificar roles) la hace el API Gateway
	// Este servicio solo expone los endpoints

	// Crear post (Andrei o Demon)
	api.POST("/posts", controllers.CreatePost)

	// Crear post anónimo (solo Network Admin)
	api.POST("/posts/anonymous", controllers.CreateAnonymousPost)

	// Obtener todos los posts (solo Andrei)
	api.GET("/posts", controllers.GetAllPosts)

	// Obtener post por ID
	api.GET("/posts/:id", controllers.GetPostByID)

	// Eliminar post (solo Andrei)
	api.DELETE("/posts/:id", controllers.DeletePost)
}
