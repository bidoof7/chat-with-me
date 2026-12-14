package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/bidoof7/chat-with-me/model"
	"github.com/bidoof7/chat-with-me/repository"
	"github.com/gorilla/websocket"
)

//	var allowedOrigins = map[string]bool{
//		"https://app.example.com": true,
//	}
//
//	var upgrader = websocket.Upgrader{
//		HandshakeTimeout:  5 * time.Second,
//		ReadBufferSize:    1024,
//		WriteBufferSize:   1024,
//		EnableCompression: false,
//
//		CheckOrigin: func(r *http.Request) bool {
//			origin := r.Header.Get("Origin")
//
//			return allowedOrigins[origin]
//		},
//	}
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")

		allowedOrigins := map[string]bool{
			"http://localhost:5500": true,
		}

		frontendURL := os.Getenv("FRONTEND_URL")
		if frontendURL != "" {
			allowedOrigins[frontendURL] = true
		}
		return allowedOrigins[origin]
	},
}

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
type MessageHandler struct {
	repo *repository.MessageRepository
}

func NewMessageHandler(
	repo *repository.MessageRepository,
) *MessageHandler {
	return &MessageHandler{repo: repo}
}

func generateClientID() string {
	bytes := make([]byte, 8)
	_, err := rand.Read(bytes)
	if err != nil {
		panic(err)
	}

	return hex.EncodeToString(bytes)
}

func (h *MessageHandler) GetMessages(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	limit := int64(50)

	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)

		if err != nil || parsed < 1 || parsed > 100 {
			http.Error(w, "Invalid limit", http.StatusBadRequest)
			return
		}

		limit = parsed
	}

	messages, err := h.repo.FindLatest(limit)
	if err != nil {
		http.Error(w, "Cannot load messages", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}

func HandleIncomingMessage(
	client *Client,
	payload []byte,
	repo *repository.MessageRepository,
	hub *Hub,
) {
	content := strings.TrimSpace(string(payload))

	if content == "" {
		return
	}

	message := model.Message{
		ClientID:  client.ID,
		Content:   content,
		CreatedAt: time.Now().UTC(),
	}

	// Lưu trước khi broadcast.
	if err := repo.Save(message); err != nil {
		log.Println("Cannot save message:", err)
		return
	}

	response, err := json.Marshal(map[string]any{
		"type":      "chat",
		"clientId":  message.ClientID,
		"content":   message.Content,
		"createdAt": message.CreatedAt,
	})

	if err != nil {
		log.Println("Cannot marshal message:", err)
		return
	}

	hub.broadcast <- response
}
