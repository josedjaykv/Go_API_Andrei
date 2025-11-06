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

// GetAvailableNetworkAdmins retorna network admins que NO son víctimas de este demon
func GetAvailableNetworkAdmins(c *gin.Context) {
	// Obtener ID del demon desde headers (enviado por Gateway)
	userIDStr := c.GetHeader("X-User-ID")
	demonID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Obtener todos los network admins desde Auth Service
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	allNetworkAdmins, err := client.GetUsersByRole(authServiceURL, "network_admin")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch network admins from auth service"})
		return
	}

	// Obtener IDs de víctimas ya asignadas a este demon
	var demonVictims []models.DemonVictim
	if err := config.DB.Where("demon_id = ?", demonID).Find(&demonVictims).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch demon victims"})
		return
	}

	// Crear mapa de IDs de víctimas para filtrado rápido
	victimIDsMap := make(map[uint]bool)
	for _, dv := range demonVictims {
		victimIDsMap[dv.VictimID] = true
	}

	// Filtrar network admins que NO son víctimas de este demon
	var availableNetworkAdmins []client.UserResponse
	for _, admin := range allNetworkAdmins {
		if !victimIDsMap[admin.ID] {
			availableNetworkAdmins = append(availableNetworkAdmins, admin)
		}
	}

	c.JSON(http.StatusOK, gin.H{"available_network_admins": availableNetworkAdmins})
}

// AssignVictim asigna un network admin como víctima de un demon
func AssignVictim(c *gin.Context) {
	var input models.AssignVictimRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Obtener ID del demon desde headers
	userIDStr := c.GetHeader("X-User-ID")
	demonID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Validar que la víctima existe y es network admin (llamada a Auth Service)
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	victim, err := client.GetUserByID(authServiceURL, input.VictimID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Network admin not found"})
		return
	}

	// Verificar que el rol es network_admin
	if victim.Role != "network_admin" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User is not a network admin"})
		return
	}

	// Verificar que no sea ya víctima de este demon
	var existingRelation models.DemonVictim
	if err := config.DB.Where("demon_id = ? AND victim_id = ?", demonID, input.VictimID).First(&existingRelation).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "This network admin is already your victim"})
		return
	}

	// Crear la relación demon-víctima
	demonVictim := models.DemonVictim{
		DemonID:  uint(demonID),
		VictimID: input.VictimID,
	}

	if err := config.DB.Create(&demonVictim).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to assign victim"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Victim assigned successfully",
		"victim": gin.H{
			"id":       victim.ID,
			"username": victim.Username,
			"email":    victim.Email,
			"role":     victim.Role,
		},
	})
}

// CreateReport crea un reporte de un demon sobre una víctima
func CreateReport(c *gin.Context) {
	var input models.ReportCreate

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Obtener ID del demon desde headers
	userIDStr := c.GetHeader("X-User-ID")
	demonID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Validar que la víctima existe (llamada a Auth Service)
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	victim, err := client.GetUserByID(authServiceURL, input.VictimID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Victim not found"})
		return
	}

	// Verificar que es network admin
	if victim.Role != "network_admin" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User is not a network admin"})
		return
	}

	// Crear el reporte
	report := models.Report{
		DemonID:     uint(demonID),
		VictimID:    input.VictimID,
		Title:       input.Title,
		Description: input.Description,
		Status:      "pending",
	}

	if err := config.DB.Create(&report).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create report"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"report": report})
}

// GetMyStats retorna las estadísticas del demon autenticado
func GetMyStats(c *gin.Context) {
	// Obtener ID del demon desde headers
	userIDStr := c.GetHeader("X-User-ID")
	demonID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var stats models.DemonStats
	stats.DemonID = uint(demonID)

	// Contar víctimas
	config.DB.Model(&models.DemonVictim{}).Where("demon_id = ?", demonID).Count(&stats.VictimsCount)

	// Contar rewards
	config.DB.Model(&models.Reward{}).Where("demon_id = ? AND type = ?", demonID, models.RewardTypeReward).Count(&stats.RewardsCount)

	// Contar punishments
	config.DB.Model(&models.Reward{}).Where("demon_id = ? AND type = ?", demonID, models.RewardTypePunishment).Count(&stats.PunishmentsCount)

	// Contar reportes
	config.DB.Model(&models.Report{}).Where("demon_id = ?", demonID).Count(&stats.ReportsCount)

	// Sumar puntos totales
	config.DB.Model(&models.Reward{}).Where("demon_id = ?", demonID).Select("COALESCE(SUM(points), 0)").Scan(&stats.TotalPoints)

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// GetMyVictims retorna las víctimas del demon autenticado
func GetMyVictims(c *gin.Context) {
	// Obtener ID del demon desde headers
	userIDStr := c.GetHeader("X-User-ID")
	demonID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Obtener relaciones demon-víctima
	var demonVictims []models.DemonVictim
	if err := config.DB.Where("demon_id = ?", demonID).Find(&demonVictims).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch victims"})
		return
	}

	// Extraer IDs de víctimas
	var victimIDs []uint
	for _, dv := range demonVictims {
		victimIDs = append(victimIDs, dv.VictimID)
	}

	// Si no hay víctimas, retornar lista vacía
	if len(victimIDs) == 0 {
		c.JSON(http.StatusOK, gin.H{"victims": []interface{}{}})
		return
	}

	// Obtener información completa de las víctimas desde Auth Service
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	victims, err := client.GetUsersByIDs(authServiceURL, victimIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch victim details from auth service"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"victims": victims})
}

// GetMyReports retorna los reportes del demon autenticado
func GetMyReports(c *gin.Context) {
	// Obtener ID del demon desde headers
	userIDStr := c.GetHeader("X-User-ID")
	demonID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var reports []models.Report
	if err := config.DB.Where("demon_id = ?", demonID).Find(&reports).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch reports"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"reports": reports})
}

// UpdateReportStatus actualiza el status de un reporte
func UpdateReportStatus(c *gin.Context) {
	reportID := c.Param("id")
	id, err := strconv.ParseUint(reportID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	var input models.ReportUpdateStatus
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Obtener ID del demon desde headers
	userIDStr := c.GetHeader("X-User-ID")
	demonID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Verificar que el reporte pertenece a este demon
	var report models.Report
	if err := config.DB.Where("id = ? AND demon_id = ?", id, demonID).First(&report).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Report not found"})
		return
	}

	// Actualizar status
	report.Status = input.Status
	if err := config.DB.Save(&report).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update report"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"report": report})
}
