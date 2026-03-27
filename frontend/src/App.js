import React, { useEffect, useState } from 'react';
import './styles.css';

const API_BASE = 'http://localhost:8080';

function boardToArray(board) {
  return board.split('').map(c => (c === '-' ? '' : c));
}

function App() {
  const [matchId, setMatchId] = useState('');
  const [playerId, setPlayerId] = useState('player-1');
  const [displayName, setDisplayName] = useState('Player1');
  const [timerMode, setTimerMode] = useState(false);
  const [match, setMatch] = useState(null);
  const [ws, setWs] = useState(null);
  const [leaderboard, setLeaderboard] = useState([]);
  const [timeLeft, setTimeLeft] = useState(0);

  useEffect(() => {
    if (match && match.id && ws == null) {
      const socket = new WebSocket(`${API_BASE.replace('http', 'ws')}/ws/match/${match.id}`);
      socket.onmessage = event => {
        const updated = JSON.parse(event.data);
        setMatch(updated);
      };
      setWs(socket);
      return () => socket.close();
    }
  }, [match]);

  useEffect(() => {
    if (match && match.timer_mode && match.turn_deadline) {
      const interval = setInterval(() => {
        const now = Math.floor(Date.now() / 1000);
        const left = match.turn_deadline - now;
        setTimeLeft(Math.max(0, left));
        if (left <= 0) {
          // Auto forfeit logic could be added here
        }
      }, 1000);
      return () => clearInterval(interval);
    }
  }, [match]);

  const createMatch = async () => {
    const response = await fetch(`${API_BASE}/api/match/create`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ player_id: playerId, name: displayName, timer_mode: timerMode }),
    });
    const data = await response.json();
    setMatch(data);
  };

  const joinMatch = async () => {
    const response = await fetch(`${API_BASE}/api/match/join`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ match_id: matchId, player_id: playerId, name: displayName }),
    });
    const data = await response.json();
    setMatch(data);
  };

  const makeMove = async (index) => {
    if (!match || match.status !== 'playing') return;
    const currentPlayer = match.turn;
    const response = await fetch(`${API_BASE}/api/game/move`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ match_id: match.id, player: currentPlayer, index }),
    });
    const data = await response.json();
    setMatch(data);
    if (ws) ws.send(JSON.stringify(data));
  };

  const loadLeaderboard = async () => {
    const response = await fetch(`${API_BASE}/api/leaderboard`);
    const data = await response.json();
    setLeaderboard(data);
  };

  function renderCell(index) {
    const val = match ? boardToArray(match.board)[index] : '';
    return (
      <button className="cell" onClick={() => makeMove(index)}>{val}</button>
    );
  }

  return (
    <div className="container">
      <h1>Tic Tac Toe (React + Gin + Nakama)</h1>
      <div className="controls">
        <input value={playerId} onChange={e => setPlayerId(e.target.value)} placeholder="Player ID" />
        <input value={displayName} onChange={e => setDisplayName(e.target.value)} placeholder="Name" />
        <label><input type="checkbox" checked={timerMode} onChange={e => setTimerMode(e.target.checked)} /> Timer Mode</label>
        <button onClick={createMatch}>Create Match</button>
        <input value={matchId} onChange={e => setMatchId(e.target.value)} placeholder="Match ID" />
        <button onClick={joinMatch}>Join Match</button>
        <button onClick={loadLeaderboard}>Load Leaderboard</button>
      </div>
      {match && (
        <div className="board-wrapper">
          <p>Match ID: {match.id} | Status: {match.status} | Turn: {match.turn} | Winner: {match.winner}</p>
          {match.timer_mode && <p>Time Left: {timeLeft}s</p>}
          <div className="board">
            {Array.from({ length: 9 }).map((_, i) => renderCell(i))}
          </div>
        </div>
      )}
      {leaderboard.length > 0 && (
        <div className="leaderboard">
          <h2>Leaderboard</h2>
          <ul>
            {leaderboard.map(entry => (
              <li key={entry.player_id}>{entry.rank}. {entry.name} - Wins: {entry.wins}, Losses: {entry.losses}, Streak: {entry.streak}</li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}

export default App;
