package controllers

import (
	"net/http"
	"os"
	"strconv"

	"monitoring-service/client"
	"monitoring-service/config"
	"monitoring-service/models"

	"github.com/gin-gonic/gin"
)

// CreateReward crea un reward o punishment para un demon (solo Andrei)
func CreateReward(c *gin.Context) {
	var input models.RewardCreate

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validar que el demon existe (llamada a Auth Service)
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	demon, err := client.GetUserByID(authServiceURL, input.DemonID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Demon not found"})
		return
	}

	// Verificar que el usuario es efectivamente un demon
	if demon.Role != "demon" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User is not a demon"})
		return
	}

	// Crear el reward/punishment
	reward := models.Reward{
		DemonID:     input.DemonID,
		Type:        input.Type,
		Title:       input.Title,
		Description: input.Description,
		Points:      input.Points,
	}

	if err := config.DB.Create(&reward).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create reward"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"reward": reward})
}

// GetPlatformStats retorna estadísticas globales de la plataforma (solo Andrei)
func GetPlatformStats(c *gin.Context) {
	var stats models.PlatformStats

	// Obtener estadísticas de usuarios desde Auth Service
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")

	// Obtener todos los usuarios
	allUsers, err := client.GetUsersByRole(authServiceURL, "")
	if err == nil {
		stats.TotalUsers = int64(len(allUsers))
	}

	// Obtener demons
	demons, err := client.GetUsersByRole(authServiceURL, "demon")
	if err == nil {
		stats.TotalDemons = int64(len(demons))
	}

	// Obtener network admins
	networkAdmins, err := client.GetUsersByRole(authServiceURL, "network_admin")
	if err == nil {
		stats.TotalNetworkAdmins = int64(len(networkAdmins))
	}

	// Obtener reportes desde monitoring_db (local)
	config.DB.Model(&models.Report{}).Count(&stats.TotalReports)

	// NOTA: TotalPosts requeriría llamar a Content Service
	// Por ahora lo dejamos en 0 o podemos agregarlo después

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// GetDemonRanking retorna un ranking de todos los demons con sus estadísticas
func GetDemonRanking(c *gin.Context) {
	// Obtener todos los demons desde Auth Service
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	demons, err := client.GetUsersByRole(authServiceURL, "demon")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch demons from auth service"})
		return
	}

	// Calcular estadísticas para cada demon
	var demonStats []models.DemonStats
	for _, demon := range demons {
		var stats models.DemonStats
		stats.DemonID = demon.ID

		// Contar víctimas
		config.DB.Model(&models.DemonVictim{}).Where("demon_id = ?", demon.ID).Count(&stats.VictimsCount)

		// Contar rewards
		config.DB.Model(&models.Reward{}).Where("demon_id = ? AND type = ?", demon.ID, models.RewardTypeReward).Count(&stats.RewardsCount)

		// Contar punishments
		config.DB.Model(&models.Reward{}).Where("demon_id = ? AND type = ?", demon.ID, models.RewardTypePunishment).Count(&stats.PunishmentsCount)

		// Contar reportes
		config.DB.Model(&models.Report{}).Where("demon_id = ?", demon.ID).Count(&stats.ReportsCount)

		// Sumar puntos totales
		config.DB.Model(&models.Reward{}).Where("demon_id = ?", demon.ID).Select("COALESCE(SUM(points), 0)").Scan(&stats.TotalPoints)

		demonStats = append(demonStats, stats)
	}

	c.JSON(http.StatusOK, gin.H{"demon_rankings": demonStats})
}

// GetAllReports retorna todos los reportes del sistema (solo Andrei)
func GetAllReports(c *gin.Context) {
	var reports []models.Report

	if err := config.DB.Find(&reports).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch reports"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"reports": reports})
}

// DeleteReport elimina un reporte (solo Andrei)
func DeleteReport(c *gin.Context) {
	reportID := c.Param("id")
	id, err := strconv.ParseUint(reportID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	// Soft delete
	if err := config.DB.Delete(&models.Report{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete report"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Report deleted successfully"})
}

// HealthCheck endpoint para verificar que el servicio está funcionando
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "monitoring-service",
	})
}
