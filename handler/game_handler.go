package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"github.com/yourorg/tictactoe/models"
	"github.com/yourorg/tictactoe/service"
)

type GameHandler struct {
	service     *service.GameService
	wsHub       *service.WebSocketHub
	leaderboard *service.LeaderboardService
}

func NewGameHandler(s *service.GameService, wsHub *service.WebSocketHub, lb *service.LeaderboardService) *GameHandler {
	return &GameHandler{service: s, wsHub: wsHub, leaderboard: lb}
}

func (h *GameHandler) CreateMatch(c *gin.Context) {
	var req models.CreateMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	match, err := h.service.CreateMatch(req.PlayerID, req.Name, req.TimerMode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, match)
}

func (h *GameHandler) JoinMatch(c *gin.Context) {
	var req models.JoinMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	match, err := h.service.JoinMatch(req.MatchID, req.PlayerID, req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, match)
}

func (h *GameHandler) GetMatch(c *gin.Context) {
	matchID := c.Param("id")
	match, err := h.service.GetMatch(matchID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, match)
}

func (h *GameHandler) MakeMove(c *gin.Context) {
	var req models.MoveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	match, err := h.service.MakeMove(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payload, _ := json.Marshal(match)
	h.wsHub.Broadcast(match.ID, payload)

	c.JSON(http.StatusOK, match)
}

func (h *GameHandler) ListMatches(c *gin.Context) {
	matches, err := h.service.ListMatches()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, matches)
}

func (h *GameHandler) GetLeaderboard(c *gin.Context) {
	limit := 10
	entries, err := h.leaderboard.GetTop(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, entries)
}

func (h *GameHandler) WebSocketGame(c *gin.Context) {
	matchID := c.Param("id")
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	defer ws.Close()

	h.wsHub.Register(matchID, ws)
	defer h.wsHub.Unregister(matchID, ws)

	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			break
		}
		h.wsHub.Broadcast(matchID, msg)
	}
}
