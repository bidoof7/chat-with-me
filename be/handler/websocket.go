package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/bidoof7/chat-with-me/auth"
	"github.com/bidoof7/chat-with-me/hub"
	"github.com/bidoof7/chat-with-me/model"
	"github.com/bidoof7/chat-with-me/repository"
)

func WSHandler(
	chatHub *hub.Hub,
	repo *repository.MessageRepository,
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := auth.GetUserIDFromContext(r.Context())
	if !ok || userID == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	log.Println("[WS] Request received")
	log.Println("[WS] Origin:", r.Header.Get("Origin"))

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("[WS] Upgrade failed:", err)
		return
	}

	log.Println("[WS] Upgrade successful")

	client := &hub.Client{
		ID:     generateClientID(),
		UserID: userID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}

	chatHub.Register(client)
	go client.WritePump()

	defer func() {
		chatHub.Unregister(client)
	}()

	for {
		_, payload, err := conn.ReadMessage()
		if err != nil {
			log.Println("Client disconnected:", client.ID, err)
			break
		}

		content := strings.TrimSpace(string(payload))

		if content == "" {
			continue
		}

		message := model.Message{
			Type:      "chat",
			ClientID:  client.ID,
			UserID:    client.UserID,
			Content:   content,
			CreatedAt: time.Now().UTC(),
		}

		// 1. Lưu vào MongoDB.
		if err := repo.Save(message); err != nil {
			log.Println("Cannot save message:", err)
			continue
		}

		// 2. Serialize thành JSON.
		data, err := json.Marshal(message)
		if err != nil {
			log.Println("Cannot marshal message:", err)
			continue
		}

		// 3. Broadcast đến các client.
		chatHub.Broadcast(data)
	}
}
