package routes

import (
	"monitoring-service/controllers"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configura todas las rutas del Monitoring Service
func SetupRoutes(r *gin.Engine) {
	// Grupo de rutas API v1
	api := r.Group("/api/v1")

	// ============================================
	// HEALTHCHECK
	// ============================================

	api.GET("/health", controllers.HealthCheck)

	// ============================================
	// RUTAS DE DEMONS
	// ============================================
	// La autorización (verificar roles) la hace el API Gateway
	// Este servicio solo expone los endpoints

	demons := api.Group("/demons")
	{
		// Ver network admins disponibles para asignar como víctimas
		demons.GET("/available-network-admins", controllers.GetAvailableNetworkAdmins)

		// Asignar una víctima
		demons.POST("/victims", controllers.AssignVictim)

		// Ver mis víctimas
		demons.GET("/victims", controllers.GetMyVictims)

		// Crear un reporte sobre una víctima
		demons.POST("/reports", controllers.CreateReport)

		// Ver mis reportes
		demons.GET("/reports", controllers.GetMyReports)

		// Actualizar status de un reporte
		demons.PUT("/reports/:id", controllers.UpdateReportStatus)

		// Ver mis estadísticas
		demons.GET("/stats", controllers.GetMyStats)
	}

	// ============================================
	// RUTAS DE ANDREI (ADMIN)
	// ============================================

	admin := api.Group("/admin")
	{
		// Crear reward o punishment para un demon
		admin.POST("/rewards", controllers.CreateReward)

		// Ver estadísticas de la plataforma
		admin.GET("/stats", controllers.GetPlatformStats)

		// Ver ranking de demons
		admin.GET("/demons/ranking", controllers.GetDemonRanking)

		// Ver todos los reportes
		admin.GET("/reports", controllers.GetAllReports)

		// Eliminar un reporte
		admin.DELETE("/reports/:id", controllers.DeleteReport)
	}
}
