package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"auction-platform/services/bid/handlers"
	"auction-platform/shared/db"
	"auction-platform/shared/pubsub"

	"github.com/gin-gonic/gin"
)

func main() {
	ctx := context.Background()

	// Initialize database
	database, err := db.NewPostgresConnection()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close()

	// Initialize Redis
	redisClient := db.NewRedisClient()
	defer redisClient.Close()

	// Initialize Pub/Sub
	pubsubClient, err := pubsub.NewClient(ctx)
	if err != nil {
		log.Fatal("Failed to create pub/sub client:", err)
	}
	defer pubsubClient.Close()

	// Create topics
	if err := pubsubClient.CreateTopicIfNotExists(ctx, "bid-submitted"); err != nil {
		log.Fatal("Failed to create topic:", err)
	}

	// Initialize handlers
	bidHandler := handlers.NewBidHandler(database, redisClient, pubsubClient)

	// Setup routes
	r := gin.Default()
	
	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Bid routes
	r.POST("/auctions/:auction_id/bids", bidHandler.CreateBid)
	r.GET("/auctions/:auction_id/bids", bidHandler.GetBidsByAuction)
	r.GET("/users/:user_id/bids", bidHandler.GetBidsByUser)

	// Start server
	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server:", err)
		}
	}()

	log.Println("Bid service started on :8080")

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}
}