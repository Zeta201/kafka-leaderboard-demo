import { useEffect, useState, useRef } from "react";

interface ScoreEntry {
  userID: string;
  score: number;
}

function App() {
  const [scores, setScores] = useState<ScoreEntry[]>([]);
  const [gameID, setGameID] = useState("snake");
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    // Connect to WebSocket
    wsRef.current = new WebSocket(
      `ws://localhost:8080/ws/leaderboard/${gameID}`
    );

    wsRef.current.onmessage = (event: MessageEvent) => {
      const data = JSON.parse(event.data);

      const newEntry: ScoreEntry = {
        userID: data.userId, // ← fix: userId
        score: data.scoreDelta, // ← fix: scoreDelta
      };

      setScores((prev) => {
        const idx = prev.findIndex((e) => e.userID === newEntry.userID);
        let updated = [...prev];
        if (idx >= 0) {
          // accumulate score instead of replacing
          updated[idx] = {
            ...updated[idx],
            score: updated[idx].score + newEntry.score,
          };
        } else {
          updated.push(newEntry);
        }
        return updated.sort((a, b) => b.score - a.score);
      });
    };

    wsRef.current.onclose = () => console.log("WebSocket closed");
    wsRef.current.onerror = (err) => console.error("WebSocket error", err);

    return () => {
      wsRef.current?.close();
    };
  }, [gameID]);

  return (
    <div className="min-h-screen bg-gray-100 p-8">
      <h1 className="text-3xl font-bold mb-6">Live Leaderboard: {gameID}</h1>

      <div className="mb-4">
        <label className="mr-2 font-semibold">Select Game:</label>
        <select
          value={gameID}
          onChange={(e) => setGameID(e.target.value)}
          className="p-2 border rounded"
        >
          <option value="snake">Snake</option>
          <option value="tetris">Tetris</option>
          <option value="pong">Pong</option>
        </select>
      </div>

      <table className="min-w-full bg-white shadow rounded">
        <thead>
          <tr className="bg-gray-200 text-left">
            <th className="py-2 px-4">Rank</th>
            <th className="py-2 px-4">Player</th>
            <th className="py-2 px-4">Score</th>
          </tr>
        </thead>
        <tbody>
          {scores.map((entry, index) => (
            <tr key={entry.userID} className="border-b hover:bg-gray-50">
              <td className="py-2 px-4">{index + 1}</td>
              <td className="py-2 px-4">{entry.userID}</td>
              <td className="py-2 px-4">{entry.score}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export default App;
