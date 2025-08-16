const WebSocket = require("ws");

const ws = new WebSocket("ws://localhost:8080/ws");

ws.on("open", () => {
  console.log("✅ Connected!");
  ws.send("Hello from Node client");
});

ws.on("message", (data) => {
  console.log("📨 Received:", data.toString());
});

ws.on("close", () => console.log("❌ Disconnected"));
