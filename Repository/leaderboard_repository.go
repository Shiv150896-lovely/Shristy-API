package Repository

import (
	"github.com/yourorg/tictactoe/database"
	"github.com/yourorg/tictactoe/models"
	"gorm.io/gorm"
)

type LeaderboardRepository struct {
	db *gorm.DB
}

func NewLeaderboardRepository() *LeaderboardRepository {
	return &LeaderboardRepository{db: database.DB}
}

func (repo *LeaderboardRepository) Get(playerID string) (*models.LeaderboardEntry, error) {
	var entry models.LeaderboardEntry
	if err := repo.db.First(&entry, "player_id = ?", playerID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return &models.LeaderboardEntry{PlayerID: playerID, Name: "", Wins: 0, Losses: 0, Streak: 0}, nil
		}
		return nil, err
	}
	return &entry, nil
}

func (repo *LeaderboardRepository) Update(entry *models.LeaderboardEntry) error {
	return repo.db.Save(entry).Error
}

func (repo *LeaderboardRepository) GetTop(limit int) ([]*models.LeaderboardEntry, error) {
	var entries []*models.LeaderboardEntry
	if err := repo.db.Order("wins DESC").Limit(limit).Find(&entries).Error; err != nil {
		return nil, err
	}
	for i, e := range entries {
		e.Rank = i + 1
	}
	return entries, nil
}
