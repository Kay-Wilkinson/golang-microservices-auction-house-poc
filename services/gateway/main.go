package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"auction-platform/services/gateway/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	// Get service URLs from environment
	auctionServiceURL := getEnvOrDefault("AUCTION_SERVICE_URL", "http://localhost:8081")
	bidServiceURL := getEnvOrDefault("BID_SERVICE_URL", "http://localhost:8082")

	// Initialize gateway handler
	gatewayHandler := handlers.NewGatewayHandler(auctionServiceURL, bidServiceURL)

	// Setup routes
	r := gin.Default()

	// CORS middleware for development
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// Auction routes
		api.POST("/auctions", gatewayHandler.ProxyToAuctionService)
		api.GET("/auctions", gatewayHandler.ProxyToAuctionService)
		api.GET("/auctions/:auction_id", gatewayHandler.ProxyToAuctionService)
		api.PUT("/auctions/:auction_id/status", gatewayHandler.ProxyToAuctionService)

		// Bid routes
		api.POST("/auctions/:auction_id/bids", gatewayHandler.ProxyToBidService)
		api.GET("/auctions/:auction_id/bids", gatewayHandler.ProxyToBidService)
		api.GET("/users/:user_id/bids", gatewayHandler.ProxyToBidService)
	}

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

	log.Println("API Gateway started on :8080")
	log.Printf("Proxying to Auction Service: %s", auctionServiceURL)
	log.Printf("Proxying to Bid Service: %s", bidServiceURL)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	if err := server.Close(); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}