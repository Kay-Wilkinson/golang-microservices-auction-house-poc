package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"auction-platform/shared/models"
	"auction-platform/shared/pubsub"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type AuctionHandler struct {
	db     *sql.DB
	pubsub *pubsub.Client
}

type CreateAuctionRequest struct {
	Title       string          `json:"title" binding:"required"`
	Description string          `json:"description"`
	StartTime   time.Time       `json:"start_time" binding:"required"`
	EndTime     time.Time       `json:"end_time" binding:"required"`
	MinBid      decimal.Decimal `json:"min_bid" binding:"required"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func NewAuctionHandler(database *sql.DB, pubsubClient *pubsub.Client) *AuctionHandler {
	return &AuctionHandler{
		db:     database,
		pubsub: pubsubClient,
	}
}

func (h *AuctionHandler) CreateAuction(c *gin.Context) {
	var req CreateAuctionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate times
	if req.EndTime.Before(req.StartTime) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "End time must be after start time"})
		return
	}

	if req.StartTime.Before(time.Now()) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Start time must be in the future"})
		return
	}

	// Create auction
	auction := models.Auction{
		ID:          uuid.New(),
		Title:       req.Title,
		Description: req.Description,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		MinBid:      req.MinBid,
		CurrentBid:  decimal.Zero,
		Status:      "pending",
		CreatedAt:   time.Now(),
	}

	// Insert auction
	insertQuery := `
		INSERT INTO auctions (id, title, description, start_time, end_time, min_bid, current_bid, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	
	_, err := h.db.Exec(insertQuery, auction.ID, auction.Title, auction.Description,
		auction.StartTime, auction.EndTime, auction.MinBid, auction.CurrentBid, auction.Status, auction.CreatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create auction"})
		return
	}

	c.JSON(http.StatusCreated, auction)
}

func (h *AuctionHandler) GetAuctions(c *gin.Context) {
	status := c.Query("status")
	
	query := `
		SELECT id, title, description, start_time, end_time, min_bid, current_bid, current_winner_id, status, created_at
		FROM auctions`
	args := []interface{}{}
	
	if status != "" {
		query += " WHERE status = $1"
		args = append(args, status)
	}
	
	query += " ORDER BY created_at DESC LIMIT 50"

	rows, err := h.db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	var auctions []models.Auction
	for rows.Next() {
		var auction models.Auction
		err := rows.Scan(&auction.ID, &auction.Title, &auction.Description,
			&auction.StartTime, &auction.EndTime, &auction.MinBid, &auction.CurrentBid,
			&auction.CurrentWinnerID, &auction.Status, &auction.CreatedAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan auction"})
			return
		}
		auctions = append(auctions, auction)
	}

	c.JSON(http.StatusOK, auctions)
}

func (h *AuctionHandler) GetAuction(c *gin.Context) {
	auctionIDStr := c.Param("auction_id")
	auctionID, err := uuid.Parse(auctionIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid auction ID"})
		return
	}

	query := `
		SELECT id, title, description, start_time, end_time, min_bid, current_bid, current_winner_id, status, created_at
		FROM auctions WHERE id = $1`

	var auction models.Auction
	err = h.db.QueryRow(query, auctionID).Scan(
		&auction.ID, &auction.Title, &auction.Description, &auction.StartTime, &auction.EndTime,
		&auction.MinBid, &auction.CurrentBid, &auction.CurrentWinnerID, &auction.Status, &auction.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Auction not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	c.JSON(http.StatusOK, auction)
}

func (h *AuctionHandler) UpdateAuctionStatus(c *gin.Context) {
	auctionIDStr := c.Param("auction_id")
	auctionID, err := uuid.Parse(auctionIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid auction ID"})
		return
	}

	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate status
	validStatuses := map[string]bool{
		"pending":   true,
		"active":    true,
		"ended":     true,
		"cancelled": true,
	}
	if !validStatuses[req.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status"})
		return
	}

	// Update auction status
	updateQuery := `UPDATE auctions SET status = $1 WHERE id = $2`
	result, err := h.db.Exec(updateQuery, req.Status, auctionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update auction"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Auction not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Auction status updated"})
}

func (h *AuctionHandler) StartBidSubscriber(ctx context.Context) error {
	return h.pubsub.Subscribe(ctx, "auction-bid-updates", h.handleBidEvent)
}

func (h *AuctionHandler) handleBidEvent(ctx context.Context, data []byte) error {
	var bidEvent models.BidEvent
	if err := json.Unmarshal(data, &bidEvent); err != nil {
		return fmt.Errorf("failed to unmarshal bid event: %w", err)
	}

	fmt.Printf("Processing bid event: %+v\n", bidEvent)

	// Update auction with new highest bid
	updateQuery := `
		UPDATE auctions 
		SET current_bid = $1, current_winner_id = $2 
		WHERE id = $3 AND current_bid < $1`

	result, err := h.db.ExecContext(ctx, updateQuery, bidEvent.Amount, bidEvent.UserID, bidEvent.AuctionID)
	if err != nil {
		return fmt.Errorf("failed to update auction: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		fmt.Printf("Updated auction %s with new highest bid: %s\n", bidEvent.AuctionID, bidEvent.Amount)
	}

	return nil
}