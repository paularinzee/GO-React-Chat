package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/paularinzee/api/pkg/websocket"
)

func serverWS(pool *websocket.Pool, w http.ResponseWriter, r *http.Request) {
	fmt.Println("Client connected")
	conn, err := websocket.Upgrade(w, r)

	if err != nil {
		log.Println(" Failed to upgrade connection:", err)
		http.Error(w, "Could not open websocket connection", http.StatusBadRequest)
		return
	}
	client := &websocket.Client{
		ID:   uuid.New().String(),
		Conn: conn,
		Pool: pool,
	}
	pool.Register <- client
	client.Read()
}

func setupRoutes() {
	pool := websocket.NewPool()
	go pool.Start()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serverWS(pool, w, r)
	})
}

func main() {
	fmt.Println("Starting server on :8080")
	setupRoutes()
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server error:", err)
	}
}
