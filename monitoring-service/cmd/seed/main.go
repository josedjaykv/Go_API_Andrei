package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// RewardType define los tipos de recompensas
type RewardType string

const (
	RewardTypeReward     RewardType = "reward"
	RewardTypePunishment RewardType = "punishment"
)

// DemonVictim modelo simplificado
type DemonVictim struct {
	ID        uint `gorm:"primaryKey"`
	DemonID   uint `gorm:"not null"`
	VictimID  uint `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Report modelo simplificado
type Report struct {
	ID          uint   `gorm:"primaryKey"`
	DemonID     uint   `gorm:"not null"`
	VictimID    uint   `gorm:"not null"`
	Title       string `gorm:"not null"`
	Description string `gorm:"not null"`
	Status      string `gorm:"default:'pending'"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Reward modelo simplificado
type Reward struct {
	ID          uint       `gorm:"primaryKey"`
	DemonID     uint       `gorm:"not null"`
	Type        RewardType `gorm:"not null"`
	Title       string     `gorm:"not null"`
	Description string     `gorm:"not null"`
	Points      int        `gorm:"default:0"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func main() {
	log.Println("Starting Monitoring Service Seeder...")

	// Esperar para que auth seeder termine
	time.Sleep(10 * time.Second)

	// Conectar a la base de datos
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	log.Printf("Connecting to database: host=%s port=%s dbname=%s", dbHost, dbPort, dbName)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connected successfully")

	// IDs de usuarios (asumiendo que auth seeder ya los creó)
	// demon1 = 2, demon2 = 3, demon3 = 4
	// victim1 = 5, victim2 = 6, victim3 = 7, victim4 = 8

	// ============================================
	// CREAR RELACIONES DEMON-VICTIM
	// ============================================
	demonVictims := []DemonVictim{
		{DemonID: 2, VictimID: 5}, // demon1 -> victim1
		{DemonID: 2, VictimID: 6}, // demon1 -> victim2
		{DemonID: 3, VictimID: 7}, // demon2 -> victim3
		{DemonID: 4, VictimID: 8}, // demon3 -> victim4
	}

	log.Println("\n--- Creating Demon-Victim relationships ---")
	for _, dv := range demonVictims {
		var existing DemonVictim
		result := db.Where("demon_id = ? AND victim_id = ?", dv.DemonID, dv.VictimID).First(&existing)

		if result.Error == gorm.ErrRecordNotFound {
			if err := db.Create(&dv).Error; err != nil {
				log.Printf("❌ Failed to create demon-victim relation: %v", err)
			} else {
				log.Printf("✅ Assigned victim %d to demon %d", dv.VictimID, dv.DemonID)
			}
		} else {
			log.Printf("⏭️  Relation demon %d -> victim %d already exists", dv.DemonID, dv.VictimID)
		}
	}

	// ============================================
	// CREAR REPORTES
	// ============================================
	reports := []Report{
		{
			DemonID:     2,
			VictimID:    5,
			Title:       "Suspicious Network Activity",
			Description: "Victim 1 has been accessing restricted areas of the network.",
			Status:      "pending",
		},
		{
			DemonID:     2,
			VictimID:    6,
			Title:       "Communication Intercept",
			Description: "Intercepted encrypted messages from victim 2.",
			Status:      "approved",
		},
		{
			DemonID:     3,
			VictimID:    7,
			Title:       "Unauthorized Access Attempt",
			Description: "Victim 3 attempted to bypass security protocols.",
			Status:      "pending",
		},
	}

	log.Println("\n--- Creating Reports ---")
	for i, report := range reports {
		var existing Report
		result := db.Where("title = ? AND demon_id = ?", report.Title, report.DemonID).First(&existing)

		if result.Error == gorm.ErrRecordNotFound {
			if err := db.Create(&report).Error; err != nil {
				log.Printf("❌ Failed to create report #%d: %v", i+1, err)
			} else {
				log.Printf("✅ Created report: \"%s\" (Demon %d -> Victim %d)", report.Title, report.DemonID, report.VictimID)
			}
		} else {
			log.Printf("⏭️  Report \"%s\" already exists", report.Title)
		}
	}

	// ============================================
	// CREAR REWARDS/PUNISHMENTS
	// ============================================
	rewards := []Reward{
		{
			DemonID:     2,
			Type:        RewardTypeReward,
			Title:       "Excellent Surveillance",
			Description: "Demon 1 has shown exceptional monitoring skills.",
			Points:      100,
		},
		{
			DemonID:     2,
			Type:        RewardTypeReward,
			Title:       "Data Collection Achievement",
			Description: "Successfully gathered critical intelligence.",
			Points:      50,
		},
		{
			DemonID:     3,
			Type:        RewardTypePunishment,
			Title:       "Missed Report Deadline",
			Description: "Failed to submit weekly report on time.",
			Points:      -25,
		},
		{
			DemonID:     4,
			Type:        RewardTypeReward,
			Title:       "Quick Response",
			Description: "Rapid response to security breach.",
			Points:      75,
		},
	}

	log.Println("\n--- Creating Rewards/Punishments ---")
	for i, reward := range rewards {
		var existing Reward
		result := db.Where("title = ? AND demon_id = ?", reward.Title, reward.DemonID).First(&existing)

		if result.Error == gorm.ErrRecordNotFound {
			if err := db.Create(&reward).Error; err != nil {
				log.Printf("❌ Failed to create reward #%d: %v", i+1, err)
			} else {
				rewardType := "Reward"
				if reward.Type == RewardTypePunishment {
					rewardType = "Punishment"
				}
				log.Printf("✅ Created %s: \"%s\" for Demon %d (%d points)", rewardType, reward.Title, reward.DemonID, reward.Points)
			}
		} else {
			log.Printf("⏭️  Reward \"%s\" already exists", reward.Title)
		}
	}

	log.Println("\n===========================================")
	log.Println("Monitoring Service Seeder completed!")
	log.Println("===========================================")
	log.Printf("Demon-Victim relations: %d\n", len(demonVictims))
	log.Printf("Reports: %d\n", len(reports))
	log.Printf("Rewards/Punishments: %d\n", len(rewards))
	log.Println("===========================================\n")
}
