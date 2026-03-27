package models

type Player struct {
	ID   string `gorm:"primaryKey;type:varchar(64)" json:"id"`
	Name string `json:"name"`
}

type GameStatus string

const (
	StatusWaiting  GameStatus = "waiting"
	StatusPlaying  GameStatus = "playing"
	StatusFinished GameStatus = "finished"
	StatusCanceled GameStatus = "canceled"
)

type Match struct {
	ID            string     `gorm:"primaryKey;type:varchar(64)" json:"id"`
	PlayerXID     string     `gorm:"type:varchar(64)" json:"player_x_id"`
	PlayerX       *Player    `gorm:"-" json:"player_x"`
	PlayerOID     string     `gorm:"type:varchar(64)" json:"player_o_id"`
	PlayerO       *Player    `gorm:"-" json:"player_o"`
	Board         string     `gorm:"type:text" json:"board"` // 9 chars of board state: 0 index shares
	Turn          string     `json:"turn"`                   // X or O
	Status        GameStatus `json:"status"`
	Winner        string     `json:"winner"` // X, O, draw, or empty
	CreatedAtUnix int64      `json:"created_at_unix"`
	TimerMode     bool       `json:"timer_mode"`
	TurnDeadline  int64      `json:"turn_deadline"` // unix timestamp
}

type MoveRequest struct {
	MatchID string `json:"match_id"`
	Player  string `json:"player"` // "X" or "O"
	Index   int    `json:"index"`  // 0-8 for board position
}

// Lobby / matchmaking
type CreateMatchRequest struct {
	PlayerID  string `json:"player_id"`
	Name      string `json:"name"`
	TimerMode bool   `json:"timer_mode"`
}

type JoinMatchRequest struct {
	MatchID  string `json:"match_id"`
	PlayerID string `json:"player_id"`
	Name     string `json:"name"`
}

type LeaderboardEntry struct {
	PlayerID string `gorm:"primaryKey;type:varchar(64)" json:"player_id"`
	Name     string `json:"name"`
	Wins     int    `json:"wins"`
	Losses   int    `json:"losses"`
	Streak   int    `json:"streak"`
	Rank     int    `json:"rank"` // computed
}
