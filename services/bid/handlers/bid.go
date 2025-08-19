package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"auction-platform/shared/db"
	"auction-platform/shared/models"
	"auction-platform/shared/pubsub"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

type BidHandler struct {
	db           *sql.DB
	redis        *redis.Client
	pubsub       *pubsub.Client
	idempotency  *db.IdempotencyStore
}

func NewBidHandler(database *sql.DB, redisClient *redis.Client, pubsubClient *pubsub.Client) *BidHandler {
	return &BidHandler{
		db:          database,
		redis:       redisClient,
		pubsub:      pubsubClient,
		idempotency: db.NewIdempotencyStore(redisClient),
	}
}

func (h *BidHandler) CreateBid(c *gin.Context) {
	auctionIDStr := c.Param("auction_id")
	auctionID, err := uuid.Parse(auctionIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid auction ID"})
		return
	}

	var req models.BidRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	// Check idempotency
	idempotencyKey := fmt.Sprintf("bid:%s", req.IdempotencyKey)
	exists, err := h.idempotency.Exists(ctx, idempotencyKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check idempotency"})
		return
	}

	if exists {
		// Return cached response
		cachedResponse, err := h.idempotency.Get(ctx, idempotencyKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get cached response"})
			return
		}

		var bid models.Bid
		if err := json.Unmarshal([]byte(cachedResponse), &bid); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse cached response"})
			return
		}

		c.JSON(http.StatusOK, bid)
		return
	}

	// Validate auction exists and is active
	var auction models.Auction
	query := `SELECT id, status, end_time, current_bid, min_bid FROM auctions WHERE id = $1`
	err = h.db.QueryRow(query, auctionID).Scan(
		&auction.ID, &auction.Status, &auction.EndTime, &auction.CurrentBid, &auction.MinBid,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Auction not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Validate auction is active
	if auction.Status != "active" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Auction is not active"})
		return
	}

	// Check if auction has ended
	if time.Now().After(auction.EndTime) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Auction has ended"})
		return
	}

	// Validate bid amount
	minRequiredBid := auction.CurrentBid
	if minRequiredBid.LessThan(auction.MinBid) {
		minRequiredBid = auction.MinBid
	}

	if req.Amount.LessThanOrEqual(minRequiredBid) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Bid must be greater than current bid of %s", minRequiredBid.String()),
		})
		return
	}

	// Create bid
	bid := models.Bid{
		ID:             uuid.New(),
		AuctionID:      auctionID,
		UserID:         req.UserID,
		Amount:         req.Amount,
		IdempotencyKey: req.IdempotencyKey,
		CreatedAt:      time.Now(),
	}

	// Insert bid
	insertQuery := `
		INSERT INTO bids (id, auction_id, user_id, amount, idempotency_key, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`
	
	_, err = h.db.Exec(insertQuery, bid.ID, bid.AuctionID, bid.UserID, 
		bid.Amount, bid.IdempotencyKey, bid.CreatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create bid"})
		return
	}

	// Cache response for idempotency
	bidJSON, _ := json.Marshal(bid)
	h.idempotency.SetWithTTL(ctx, idempotencyKey, string(bidJSON), 15*time.Minute)

	// Publish bid event
	bidEvent := models.BidEvent{
		BidID:     bid.ID,
		AuctionID: bid.AuctionID,
		UserID:    bid.UserID,
		Amount:    bid.Amount,
		Timestamp: bid.CreatedAt,
	}

	if err := h.pubsub.Publish(ctx, "bid-submitted", bidEvent); err != nil {
		// Log error but don't fail the request
		fmt.Printf("Failed to publish bid event: %v\n", err)
	}

	c.JSON(http.StatusCreated, bid)
}

func (h *BidHandler) GetBidsByAuction(c *gin.Context) {
	auctionIDStr := c.Param("auction_id")
	auctionID, err := uuid.Parse(auctionIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid auction ID"})
		return
	}

	query := `
		SELECT id, auction_id, user_id, amount, idempotency_key, created_at
		FROM bids 
		WHERE auction_id = $1 
		ORDER BY created_at DESC
		LIMIT 50`

	rows, err := h.db.Query(query, auctionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	var bids []models.Bid
	for rows.Next() {
		var bid models.Bid
		err := rows.Scan(&bid.ID, &bid.AuctionID, &bid.UserID, &bid.Amount, 
			&bid.IdempotencyKey, &bid.CreatedAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan bid"})
			return
		}
		bids = append(bids, bid)
	}

	c.JSON(http.StatusOK, bids)
}

func (h *BidHandler) GetBidsByUser(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	query := `
		SELECT id, auction_id, user_id, amount, idempotency_key, created_at
		FROM bids 
		WHERE user_id = $1 
		ORDER BY created_at DESC
		LIMIT 50`

	rows, err := h.db.Query(query, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	var bids []models.Bid
	for rows.Next() {
		var bid models.Bid
		err := rows.Scan(&bid.ID, &bid.AuctionID, &bid.UserID, &bid.Amount, 
			&bid.IdempotencyKey, &bid.CreatedAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan bid"})
			return
		}
		bids = append(bids, bid)
	}

	c.JSON(http.StatusOK, bids)
}