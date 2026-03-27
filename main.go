package main

import (
	"log"

	"github.com/yourorg/tictactoe/Repository"
	"github.com/yourorg/tictactoe/config"
	"github.com/yourorg/tictactoe/database"
	"github.com/yourorg/tictactoe/handler"
	"github.com/yourorg/tictactoe/middleware"
	"github.com/yourorg/tictactoe/routes"
	"github.com/yourorg/tictactoe/service"
)

func main() {
	cfg := config.Load()

	database.Init()

	repo := Repository.NewMatchRepository()
	lbRepo := Repository.NewLeaderboardRepository()
	svc := service.NewGameService(repo, service.NewLeaderboardService(lbRepo))
	wsHub := service.NewWebSocketHub()
	gameHandler := handler.NewGameHandler(svc, wsHub, service.NewLeaderboardService(lbRepo))

	router := routes.SetupRouter(gameHandler)

	router.Use(middleware.SetupCors())
	router.Use(middleware.Logger())
	router.Use(middleware.Recovery())

	log.Printf("starting server on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
