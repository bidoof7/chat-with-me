package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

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
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	client := &hub.Client{
		ID:   generateClientID(),
		Conn: conn,
	}

	chatHub.Register(client)

	defer func() {
		chatHub.Unregister(client)
		conn.Close()
	}()

	// Gửi client ID cho FE.
	welcome := model.Message{
		Type:     "connected",
		ClientID: client.ID,
	}

	if err := conn.WriteJSON(welcome); err != nil {
		log.Println("Cannot send welcome:", err)
		return
	}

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
