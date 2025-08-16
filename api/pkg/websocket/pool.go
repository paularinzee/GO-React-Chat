package websocket

import (
	"fmt"
)

type Pool struct {
	Register   chan *Client
	Unregister chan *Client
	Clients    map[*Client]bool
	Broadcast  chan Message
}

func NewPool() *Pool {
	return &Pool{
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Clients:    make(map[*Client]bool),
		Broadcast:  make(chan Message),
	}
}

func (pool *Pool) Start() {
	for {
		select {
		case client := <-pool.Register:
			if _, ok := pool.Clients[client]; !ok { // only register if not already present
				pool.Clients[client] = true
				fmt.Println("Connection pool size:", len(pool.Clients))
				fmt.Println("New client joined:", client.ID)

				// Notify everyone
				pool.broadcastToAll(Message{
					Type: "join",
					Body: fmt.Sprintf("Client %s has joined the chat!", client.ID),
					From: "server",
				})
			}

		case client := <-pool.Unregister:
			if _, ok := pool.Clients[client]; ok {
				delete(pool.Clients, client)
				fmt.Println("Client left:", client.ID)
				fmt.Println("Connection pool size:", len(pool.Clients))

				pool.broadcastToAll(Message{
					Type: "leave",
					Body: fmt.Sprintf("Client %s has left the chat!", client.ID),
					From: "server",
				})
			}

		case message := <-pool.Broadcast:
			fmt.Printf("📢 Broadcasting from %s: %s\n", message.From, message.Body)
			pool.broadcastToAll(message)
		}
	}
}

func (pool *Pool) broadcastToAll(message Message) {
	var disconnected []*Client

	for client := range pool.Clients {
		if err := client.Write(message); err != nil {
			fmt.Println("Error writing message to client:", err)
			client.Conn.Close()
			disconnected = append(disconnected, client)
		}
	}

	for _, client := range disconnected {
		delete(pool.Clients, client)
	}
}
