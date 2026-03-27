package database

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/yourorg/tictactoe/models"
)

var DB *gorm.DB

func Init() {
	var err error
	DB, err = gorm.Open(sqlite.Open("tictactoe.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	err = DB.AutoMigrate(&models.Match{}, &models.Player{}, &models.LeaderboardEntry{})
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	log.Println("database initialized (sqlite)")
}
