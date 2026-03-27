package Repository

import (
	"errors"

	"github.com/yourorg/tictactoe/database"
	"github.com/yourorg/tictactoe/models"
	"gorm.io/gorm"
)

var (
	ErrMatchNotFound = errors.New("match not found")
)

type MatchRepository struct {
	db *gorm.DB
}

func NewMatchRepository() *MatchRepository {
	return &MatchRepository{db: database.DB}
}

func (repo *MatchRepository) Create(match *models.Match) error {
	if err := repo.db.Create(match).Error; err != nil {
		return err
	}
	return nil
}

func (repo *MatchRepository) Get(matchID string) (*models.Match, error) {
	var match models.Match
	if err := repo.db.Preload("PlayerX").Preload("PlayerO").First(&match, "id = ?", matchID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMatchNotFound
		}
		return nil, err
	}
	return &match, nil
}

func (repo *MatchRepository) Update(match *models.Match) error {
	return repo.db.Save(match).Error
}

func (repo *MatchRepository) List() ([]*models.Match, error) {
	var matches []*models.Match
	if err := repo.db.Preload("PlayerX").Preload("PlayerO").Find(&matches).Error; err != nil {
		return nil, err
	}
	return matches, nil
}
