package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/joho/godotenv"

	"ticket-system/internal/config"
	"ticket-system/internal/routes"
)

func main() {

	godotenv.Load()

	config.ConnectDB()

	router := routes.SetupRouter()

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {

		log.Println("Server started on " + "http://localhost:"+ port)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {

			log.Fatalf("Server error: %v", err)

		}

	}()

	// Listen for shutdown signal
	quit := make(chan os.Signal, 1)

	signal.Notify(quit, os.Interrupt)

	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	if err := server.Shutdown(ctx); err != nil {

		log.Fatal("Server forced shutdown:", err)

	}

	log.Println("Server exiting")

}
