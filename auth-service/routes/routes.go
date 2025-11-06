package routes

import (
	"auth-service/controllers"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configura todas las rutas del Auth Service
func SetupRoutes(r *gin.Engine) {
	// Grupo de rutas API v1
	api := r.Group("/api/v1")

	// ============================================
	// RUTAS PÚBLICAS (sin autenticación)
	// ============================================

	// Autenticación
	api.POST("/register", controllers.Register)
	api.POST("/login", controllers.Login)

	// Healthcheck
	api.GET("/health", controllers.HealthCheck)

	// ============================================
	// RUTAS PARA GESTIÓN DE USUARIOS
	// ============================================
	// NOTA: La autorización (verificar roles) la hace el API Gateway
	// Este servicio solo expone los endpoints

	// Listar todos los usuarios
	api.GET("/users", controllers.GetAllUsers)

	// Obtener usuario por ID (usado por otros microservicios)
	api.GET("/users/:id", controllers.GetUserByID)

	// Obtener usuarios por IDs (batch request)
	api.POST("/users/batch", controllers.GetUsersByIDs)

	// Obtener usuarios por rol (ej: ?role=network_admin)
	api.GET("/users/by-role", controllers.GetUsersByRole)

	// Eliminar usuario
	api.DELETE("/users/:id", controllers.DeleteUser)

	// ============================================
	// RUTAS INTERNAS (para comunicación entre microservicios)
	// ============================================
	// Estas rutas son llamadas directamente por otros servicios
	// No pasan por el API Gateway

	internal := r.Group("/internal")
	{
		// Validar si un usuario existe
		internal.GET("/users/:id", controllers.GetUserByID)

		// Obtener múltiples usuarios
		internal.POST("/users/batch", controllers.GetUsersByIDs)

		// Filtrar usuarios por rol
		internal.GET("/users/by-role", controllers.GetUsersByRole)
	}
}
