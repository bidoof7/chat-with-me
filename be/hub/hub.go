package hub

import (
	"log"

	"github.com/gorilla/websocket"
)

type Client struct {
	ID   string
	Conn *websocket.Conn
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
			log.Printf("Client joined: ID=%s, Total:%d", client.ID, len(h.clients))

		case client := <-h.unregister:
			if h.clients[client] {
				delete(h.clients, client)
				client.Conn.Close()
				log.Printf("Client left: ID=%s, Total:%d", client.ID, len(h.clients))
			}

		case message := <-h.broadcast:
			for client := range h.clients {
				err := client.Conn.WriteMessage(
					websocket.TextMessage,
					message,
				)

				if err != nil {
					delete(h.clients, client)
					client.Conn.Close()
					log.Println("Write error:", err)
				}
			}
		}
	}
}
