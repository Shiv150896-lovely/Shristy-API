package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/yourorg/tictactoe/handler"
)

func SetupRouter(h *handler.GameHandler) *gin.Engine {
	r := gin.New()

	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	api := r.Group("/api")
	{
		api.POST("/match/create", h.CreateMatch)
		api.POST("/match/join", h.JoinMatch)
		api.GET("/match/:id", h.GetMatch)
		api.GET("/matches", h.ListMatches)
		api.POST("/game/move", h.MakeMove)
		api.GET("/leaderboard", h.GetLeaderboard)
	}

	r.GET("/ws/match/:id", h.WebSocketGame)

	api.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}
