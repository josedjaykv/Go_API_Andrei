package models

// DemonStats contiene estadísticas de un Demon específico
type DemonStats struct {
	DemonID          uint  `json:"demon_id"`
	VictimsCount     int64 `json:"victims_count"`     // Número de víctimas asignadas
	RewardsCount     int64 `json:"rewards_count"`     // Número de rewards recibidos
	PunishmentsCount int64 `json:"punishments_count"` // Número de punishments recibidos
	TotalPoints      int64 `json:"total_points"`      // Suma total de puntos
	ReportsCount     int64 `json:"reports_count"`     // Número de reportes creados
}

// PlatformStats contiene estadísticas globales de la plataforma
// NOTA: Estos datos vienen de múltiples microservicios
type PlatformStats struct {
	TotalUsers         int64 `json:"total_users"`          // De Auth Service
	TotalDemons        int64 `json:"total_demons"`         // De Auth Service
	TotalNetworkAdmins int64 `json:"total_network_admins"` // De Auth Service
	TotalPosts         int64 `json:"total_posts"`          // De Content Service (por ahora no lo pediremos)
	TotalReports       int64 `json:"total_reports"`        // De Monitoring Service
}
