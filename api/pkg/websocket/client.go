package websocket

import (
	"fmt"
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

type Client struct {
	ID   string
	Conn *websocket.Conn
	Pool *Pool
	mux  sync.Mutex
}

type Message struct {
	Type string `json:"type"`
	Body string `json:"body"`
	From string `json:"from,omitempty"`
}

// Thread-safe write method
func (c *Client) Write(message Message) error {
	c.mux.Lock()
	defer c.mux.Unlock()
	return c.Conn.WriteJSON(message)
}

func (c *Client) Read() {
	defer func() {
		c.Pool.Unregister <- c
		c.Conn.Close()
		log.Printf("Client %s disconnected\n", c.ID)
	}()

	for {
		_, p, err := c.Conn.ReadMessage()
		if err != nil {
			log.Printf("Error reading message from %s: %v\n", c.ID, err)
			return
		}
		message := Message{Type: "chat", Body: string(p), From: c.ID}
		c.Pool.Broadcast <- message
		fmt.Printf("Received from %s: %+v\n", c.ID, message)
	}
}
