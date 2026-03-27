# Tic-Tac-Toe Frontend

React frontend for real-time Tic-Tac-Toe.

## Start locally
1. `cd frontend`
2. `npm install`
3. `npm start`

## Behavior
- `POST /api/match/create` to create match
- `POST /api/match/join` to join existing match
- `POST /api/game/move` to play moves
- `ws://localhost:8080/ws/match/{matchId}` for live updates
