package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type User struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Auction struct {
	ID              uuid.UUID       `json:"id" db:"id"`
	Title           string          `json:"title" db:"title"`
	Description     string          `json:"description" db:"description"`
	StartTime       time.Time       `json:"start_time" db:"start_time"`
	EndTime         time.Time       `json:"end_time" db:"end_time"`
	MinBid          decimal.Decimal `json:"min_bid" db:"min_bid"`
	CurrentBid      decimal.Decimal `json:"current_bid" db:"current_bid"`
	CurrentWinnerID *uuid.UUID      `json:"current_winner_id" db:"current_winner_id"`
	Status          string          `json:"status" db:"status"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
}

type Bid struct {
	ID             uuid.UUID       `json:"id" db:"id"`
	AuctionID      uuid.UUID       `json:"auction_id" db:"auction_id"`
	UserID         uuid.UUID       `json:"user_id" db:"user_id"`
	Amount         decimal.Decimal `json:"amount" db:"amount"`
	IdempotencyKey string          `json:"idempotency_key" db:"idempotency_key"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
}

type BidRequest struct {
	IdempotencyKey string          `json:"idempotency_key" binding:"required"`
	UserID         uuid.UUID       `json:"user_id" binding:"required"`
	Amount         decimal.Decimal `json:"amount" binding:"required"`
}

type BidEvent struct {
	BidID     uuid.UUID       `json:"bid_id"`
	AuctionID uuid.UUID       `json:"auction_id"`
	UserID    uuid.UUID       `json:"user_id"`
	Amount    decimal.Decimal `json:"amount"`
	Timestamp time.Time       `json:"timestamp"`
}

type AuctionEvent struct {
	AuctionID uuid.UUID `json:"auction_id"`
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}