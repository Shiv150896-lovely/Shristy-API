package service

import (
	"errors"
	"time"

	"github.com/google/uuid"

	repo "github.com/yourorg/tictactoe/Repository"
	"github.com/yourorg/tictactoe/Utils"
	"github.com/yourorg/tictactoe/models"
)

var (
	ErrInvalidMove       = errors.New("invalid move")
	ErrNotYourTurn       = errors.New("not your turn")
	ErrMatchFull         = errors.New("match already has two players")
	ErrMatchNotReady     = errors.New("match not ready")
	ErrInvalidPlayerType = errors.New("invalid player type")
)

type GameService struct {
	repo        *repo.MatchRepository
	leaderboard *LeaderboardService
}

func NewGameService(r *repo.MatchRepository, lb *LeaderboardService) *GameService {
	return &GameService{repo: r, leaderboard: lb}
}

func (s *GameService) CreateMatch(playerID, name string, timerMode bool) (*models.Match, error) {
	match := &models.Match{
		ID:            uuid.NewString(),
		PlayerXID:     playerID,
		PlayerX:       &models.Player{ID: playerID, Name: name},
		PlayerOID:     "",
		PlayerO:       nil,
		Board:         "---------",
		Turn:          "X",
		Status:        models.StatusWaiting,
		Winner:        "",
		CreatedAtUnix: time.Now().Unix(),
		TimerMode:     timerMode,
		TurnDeadline:  0,
	}
	err := s.repo.Create(match)
	return match, err
}

func (s *GameService) JoinMatch(matchID, playerID, name string) (*models.Match, error) {
	m, err := s.repo.Get(matchID)
	if err != nil {
		return nil, err
	}
	if m.PlayerO != nil {
		return nil, ErrMatchFull
	}
	m.PlayerOID = playerID
	m.PlayerO = &models.Player{ID: playerID, Name: name}
	m.Status = models.StatusPlaying
	if m.TimerMode {
		m.TurnDeadline = time.Now().Unix() + 30
	}
	err = s.repo.Update(m)
	return m, err
}

func (s *GameService) GetMatch(matchID string) (*models.Match, error) {
	return s.repo.Get(matchID)
}

func (s *GameService) MakeMove(req *models.MoveRequest) (*models.Match, error) {
	m, err := s.repo.Get(req.MatchID)
	if err != nil {
		return nil, err
	}
	if m.Status != models.StatusPlaying {
		return nil, ErrMatchNotReady
	}
	if req.Index < 0 || req.Index > 8 {
		return nil, ErrInvalidMove
	}

	boardArr := Utils.BoardStringToArray(m.Board)
	if boardArr[req.Index] != "" {
		return nil, ErrInvalidMove
	}
	if req.Player != m.Turn {
		return nil, ErrNotYourTurn
	}

	boardArr[req.Index] = req.Player
	m.Board = Utils.BoardArrayToString(boardArr)

	winner, done := Utils.CheckWinner(boardArr)
	if done {
		m.Status = models.StatusFinished
		m.Winner = winner
		// Update leaderboard
		if winner == "X" {
			s.leaderboard.UpdateStats(m.PlayerXID, m.PlayerX.Name, "win")
			s.leaderboard.UpdateStats(m.PlayerOID, m.PlayerO.Name, "loss")
		} else if winner == "O" {
			s.leaderboard.UpdateStats(m.PlayerOID, m.PlayerO.Name, "win")
			s.leaderboard.UpdateStats(m.PlayerXID, m.PlayerX.Name, "loss")
		}
	} else {
		if m.Turn == "X" {
			m.Turn = "O"
		} else {
			m.Turn = "X"
		}
		if m.TimerMode {
			m.TurnDeadline = time.Now().Unix() + 30
		}
	}

	err = s.repo.Update(m)
	return m, err
}

func (s *GameService) ListMatches() ([]*models.Match, error) {
	return s.repo.List()
}
