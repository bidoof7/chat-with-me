package main

import (
	"log"
	"net/http"

	"github.com/bidoof7/chat-with-me/db"
	"github.com/bidoof7/chat-with-me/handler"
	"github.com/bidoof7/chat-with-me/hub"
	"github.com/bidoof7/chat-with-me/repository"
)

func main() {
	db, err := db.ConnectMongoDB(
		"",
	)
	if err != nil {
		log.Fatal(err)
	}

	messageRepo := repository.NewMessageRepository(db)

	messageHandler := handler.NewMessageHandler(messageRepo)

	chatHub := hub.NewHub()

	go chatHub.Run()

	http.HandleFunc(
		"/api/messages",
		messageHandler.GetMessages,
	)

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handler.WSHandler(chatHub, messageRepo, w, r)
	})

	log.Println("Server running at :8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
