package service

import (
	"github.com/yourorg/tictactoe/Repository"
	"github.com/yourorg/tictactoe/models"
)

type LeaderboardService struct {
	repo *Repository.LeaderboardRepository
}

func NewLeaderboardService(r *Repository.LeaderboardRepository) *LeaderboardService {
	return &LeaderboardService{repo: r}
}

func (s *LeaderboardService) UpdateStats(playerID, name, result string) error {
	entry, err := s.repo.Get(playerID)
	if err != nil {
		return err
	}
	entry.Name = name
	if result == "win" {
		entry.Wins++
		entry.Streak++
	} else if result == "loss" {
		entry.Losses++
		entry.Streak = 0
	}
	return s.repo.Update(entry)
}

func (s *LeaderboardService) GetTop(limit int) ([]*models.LeaderboardEntry, error) {
	return s.repo.GetTop(limit)
}
