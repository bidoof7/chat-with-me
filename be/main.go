package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/bidoof7/chat-with-me/auth"
	"github.com/bidoof7/chat-with-me/db"
	"github.com/bidoof7/chat-with-me/handler"
	"github.com/bidoof7/chat-with-me/hub"
	"github.com/bidoof7/chat-with-me/middleware"
	"github.com/bidoof7/chat-with-me/repository"
)

func main() {
	// Log init
	initLogger()

	// Database inject
	mongoURI := os.Getenv("MONGO_URI")

	if mongoURI == "" {
		log.Fatal("MONGO_URI environment variable is required")
	}

	database, err := db.ConnectMongoDB(mongoURI)
	if err != nil {
		log.Fatal(err)
	}

	// Repository inject
	messageRepo := repository.NewMessageRepository(database)
	userRepo := repository.NewUserRepository(database)

	// Ensure MongoDB indexes
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	if err := userRepo.EnsureIndexes(ctx); err != nil {
		cancel()
		log.Fatal("Failed to create user indexes:", err)
	}

	cancel()

	// Handler inject
	messageHandler := handler.NewMessageHandler(messageRepo)
	authHandler := handler.NewAuthHandler(userRepo)

	// Hub
	chatHub := hub.NewHub()

	go chatHub.Run()

	// Google OAuth
	googleAuth, err := auth.NewGoogleAuth(context.Background(), userRepo)
	if err != nil {
		log.Fatal("Google OAuth initialization failed:", err)
	}

	http.HandleFunc("/auth/google/login", googleAuth.Login)
	http.HandleFunc("/auth/google/callback", googleAuth.Callback)
	http.Handle(
		"/api/me",
		auth.JWTMiddleware(
			http.HandlerFunc(authHandler.Me),
		),
	)

	http.Handle(
		"/api/messages",
		auth.JWTMiddleware(
			http.HandlerFunc(messageHandler.GetMessages),
		),
	)

	http.Handle(
		"/ws",
		auth.JWTMiddleware(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handler.WSHandler(chatHub, messageRepo, w, r)
			}),
		),
	)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running at :%s", port)
	log.Fatal(
		http.ListenAndServe(
			":"+port,
			middleware.CORS(http.DefaultServeMux),
		),
	)
}

func initLogger() {
	if err := os.MkdirAll("/app/logs", 0755); err != nil {
		panic(err)
	}

	file, err := os.OpenFile(
		"/app/logs/app.log",
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0644,
	)
	if err != nil {
		panic(err)
	}

	log.SetOutput(io.MultiWriter(os.Stdout, file))
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	log.Println("Logger initialized")
}
