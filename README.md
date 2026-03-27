# Multiplayer Tic-Tac-Toe with Nakama (Gin + Go)

## Overview
Backend service for server-authoritative multiplayer Tic-Tac-Toe with Gin + Go. This repo contains a full folder structure:
- config/
- database/
- handler/
- middleware/
- service/
- models/
- Utils/
- Repository/
- routes/
- .env
- main.go

## Setup
1. Install Go 1.20+
2. `go mod init github.com/yourorg/tictactoe` (or adjust module path)
3. `go get github.com/gin-gonic/gin github.com/joho/godotenv github.com/google/uuid`
4. `go run main.go`

## API Endpoints and Purpose
- `POST /api/match/create`: create game room and register player X
- `POST /api/match/join`: join existing room as player O
- `GET /api/match/:id`: retrieve match state
- `GET /api/matches`: list active match rooms
- `POST /api/game/move`: make a validated move (server-authoritative), with websocket broadcast
- `GET /api/health`: health check
- `GET /ws/match/:id`: websocket endpoint for real-time match updates

## Persistence
- SQLite via GORM at `tictactoe.db`
- Game state persisted in `matches`, `players`

## Nakama integration
- Configuration values in `.env` allow hooking into Nakama runtime and/or session token exchange
- In production, use Nakama Service RPC or realtime features for cross-client sync; this project included internal websocket hub for local development

## Frontend
- React frontend is in `frontend/`
- Run `cd frontend && npm install && npm start`
- Uses backend at `http://localhost:8080` and websocket `ws://localhost:8080/ws/match/:id`

## Server-Authoritative Game Logic
- Move validation on server (turn, board bounds, position empty)
- Game state persisted in repository
- Win/draw detection in `Utils.CheckWinner`

## Matchmaking
- Create room + join room endpoints
- Status transitions: waiting -> playing -> finished

## Deployment
- Use environment vars in `.env`
- For production, wire Nakama client currently placeholder config in `config/config.go`

## Testing Multiplayer Functionality
1. Run `go test ./...` for unit tests (game logic, board conversions).
2. Start server: `go run main.go`
3. Test API endpoints with tools like Postman or curl:
   - Create match: `POST /api/match/create` with `{"player_id": "p1", "name": "Alice", "timer_mode": false}`
   - Join match: `POST /api/match/join` with `{"match_id": "...", "player_id": "p2", "name": "Bob"}`
   - Make move: `POST /api/game/move` with `{"match_id": "...", "player": "X", "index": 0}`
   - Get leaderboard: `GET /api/leaderboard`
4. For websockets: Connect to `ws://localhost:8080/ws/match/{matchId}` to receive real-time updates.
5. Frontend: `cd frontend && npm install && npm start`, open browser to test UI.

## Deployment
1. **Backend (Nakama + Go)**: Deploy to AWS EC2 or ECS.
   - Build: `go build -o tictactoe main.go`
   - Run with env vars: `PORT=8080 NAKAMA_HOST=...`
   - Use Docker: `docker build -t tictactoe .` (add Dockerfile if needed)
2. **Frontend**: Deploy to Vercel/Netlify or AWS S3.
   - Build: `npm run build`
   - Serve static files.
3. **Database**: SQLite for dev; use PostgreSQL/MySQL in prod, update `database/db.go`.
4. **Nakama**: Deploy Nakama server to AWS, configure endpoints in `.env`.

## Architecture Notes
- Server-authoritative: All moves validated on server, state persisted.
- Real-time: Websockets broadcast game updates.
- Matchmaking: Simple create/join; auto-pairing not implemented (extend for full matchmaking).
- Leaderboard: Persisted stats, top 10 returned.
- Timer: 30s per turn in timer mode, deadline tracked.
