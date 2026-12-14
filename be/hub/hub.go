package hub

import (
	"log"

	"github.com/gorilla/websocket"
)

type Client struct {
	ID     string
	UserID string
	Conn   *websocket.Conn
	Send   chan []byte
}

type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan []byte
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan []byte),
	}
}
func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

func (h *Hub) Broadcast(message []byte) {
	h.broadcast <- message
}
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true

			log.Printf(
				"Client joined: ID=%s, UserID=%s, Total=%d",
				client.ID,
				client.UserID,
				len(h.clients),
			)

		case client := <-h.unregister:
			if h.clients[client] {
				delete(h.clients, client)
				close(client.Send)

				log.Printf("Client left: ID=%s, Total:%d", client.ID, len(h.clients))
			}

		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.Send <- message:
					// Message queued successfully.

				default:
					// Client is too slow to receive messages.
					delete(h.clients, client)
					close(client.Send)

					log.Printf(
						"Client removed: ID=%s, send buffer full",
						client.ID,
					)
				}
			}
		}
	}
}

// WritePump is the only goroutine allowed to write
// application messages to this WebSocket connection.
func (c *Client) WritePump() {
	defer c.Conn.Close()

	for {
		message, ok := <-c.Send

		if !ok {
			// Hub closed the Send channel.
			c.Conn.WriteMessage(
				websocket.CloseMessage,
				[]byte{},
			)
			return
		}

		err := c.Conn.WriteMessage(
			websocket.TextMessage,
			message,
		)

		if err != nil {
			log.Println("WebSocket write error:", err)
			return
		}
	}
}
