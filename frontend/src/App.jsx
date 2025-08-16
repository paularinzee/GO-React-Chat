import { useEffect, useRef, useState } from "react";
import "./App.css";

const CLIENT_ID_KEY = "chatClientId";

function App() {
  const [messages, setMessages] = useState([]);
  const [input, setInput] = useState("");
  const ws = useRef(null);
  const reconnectTimeout = useRef(null);
  const clientId = useRef(localStorage.getItem(CLIENT_ID_KEY) || crypto.randomUUID());

  useEffect(() => {
    localStorage.setItem(CLIENT_ID_KEY, clientId.current);

    const connectWS = () => {
      if (ws.current && ws.current.readyState === WebSocket.OPEN) return;

      ws.current = new WebSocket(`ws://localhost:8080/ws?clientId=${clientId.current}`);

      ws.current.onopen = () => {
        console.log("✅ Connected to WebSocket server");
      };

      ws.current.onmessage = (event) => {
        try {
          const message = JSON.parse(event.data);
          setMessages((prev) => {
            // Avoid duplicates
            if (prev.some((m) => m.body === message.body && m.from === message.from)) return prev;
            return [...prev, message];
          });
        } catch {
          console.error("Invalid message:", event.data);
        }
      };

      ws.current.onclose = () => {
        console.log("❌ Disconnected from WebSocket server, retrying in 2s...");
        reconnectTimeout.current = setTimeout(connectWS, 2000);
      };

      ws.current.onerror = (err) => {
        console.error("WebSocket error:", err);
        ws.current.close();
      };
    };

    connectWS();

    return () => {
      if (reconnectTimeout.current) clearTimeout(reconnectTimeout.current);
      ws.current?.close();
    };
  }, []);

  const sendMessage = () => {
    if (!ws.current || ws.current.readyState !== WebSocket.OPEN) {
      console.log("⚠️ WebSocket not open yet");
      return;
    }
    if (input.trim() !== "") {
      ws.current.send(input);
      setInput("");
    }
  };

  return (
    <div className="app">
      <h1>💬 WebSocket Chat</h1>

      <div className="chat-box">
        {messages.map((msg, idx) => (
          <div
            key={idx}
            className={`message ${msg.type === "system" ? "system" : "user"}`}
          >
            {msg.type === "system" ? (
              <span>🔔 {msg.body}</span>
            ) : (
              <>
                <span className="from">{msg.from || "User"}:</span> {msg.body}
              </>
            )}
          </div>
        ))}
      </div>

      <div className="input-area">
        <input
  type="text"
  value={input}
  onChange={(e) => setInput(e.target.value)}
  onKeyDown={(e) => {
    if (e.key === "Enter") sendMessage();
  }}
  placeholder="Type your message..."
/>

        <button onClick={sendMessage}>Send</button>
      </div>
    </div>
  );
}

export default App;
