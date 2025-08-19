#!/bin/bash

# Test script for the auction platform API

BASE_URL="http://localhost:8080/api/v1"
USER_ID="550e8400-e29b-41d4-a716-446655440000"
USER_ID_2="550e8400-e29b-41d4-a716-446655440001"

echo "🧪 Testing Auction Platform API..."
echo ""

# Test 1: Create an auction
echo "1️⃣  Creating a new auction..."
AUCTION_RESPONSE=$(curl -s -X POST "$BASE_URL/auctions" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Laptop Auction",
    "description": "MacBook Pro 2023 - Like New",
    "start_time": "'$(date -u -d '+1 minute' +%Y-%m-%dT%H:%M:%SZ)'",
    "end_time": "'$(date -u -d '+1 hour' +%Y-%m-%dT%H:%M:%SZ)'",
    "min_bid": "500.00"
  }')

AUCTION_ID=$(echo "$AUCTION_RESPONSE" | grep -o '"id":"[^"]*"' | cut -d'"' -f4)

if [ -n "$AUCTION_ID" ]; then
    echo "✅ Auction created with ID: $AUCTION_ID"
else
    echo "❌ Failed to create auction"
    echo "$AUCTION_RESPONSE"
    exit 1
fi

# Test 2: Update auction to active status
echo ""
echo "2️⃣  Setting auction to active..."
curl -s -X PUT "$BASE_URL/auctions/$AUCTION_ID/status" \
  -H "Content-Type: application/json" \
  -d '{"status": "active"}' > /dev/null

echo "✅ Auction set to active"

# Test 3: Get auction details
echo ""
echo "3️⃣  Getting auction details..."
AUCTION_DETAILS=$(curl -s "$BASE_URL/auctions/$AUCTION_ID")
echo "$AUCTION_DETAILS" | jq '.' 2>/dev/null || echo "$AUCTION_DETAILS"

# Test 4: Place a bid (with idempotency)
echo ""
echo "4️⃣  Placing first bid..."
IDEMPOTENCY_KEY_1=$(uuidgen)
BID_RESPONSE_1=$(curl -s -X POST "$BASE_URL/auctions/$AUCTION_ID/bids" \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "'$IDEMPOTENCY_KEY_1'",
    "user_id": "'$USER_ID'",
    "amount": "750.00"
  }')

echo "$BID_RESPONSE_1" | jq '.' 2>/dev/null || echo "$BID_RESPONSE_1"

# Test 5: Place the same bid again (test idempotency)
echo ""
echo "5️⃣  Placing same bid again (testing idempotency)..."
BID_RESPONSE_2=$(curl -s -X POST "$BASE_URL/auctions/$AUCTION_ID/bids" \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "'$IDEMPOTENCY_KEY_1'",
    "user_id": "'$USER_ID'",
    "amount": "750.00"
  }')

echo "$BID_RESPONSE_2" | jq '.' 2>/dev/null || echo "$BID_RESPONSE_2"
echo "✅ Idempotency check completed"

# Test 6: Place a higher bid from different user
echo ""
echo "6️⃣  Placing higher bid from different user..."
IDEMPOTENCY_KEY_2=$(uuidgen)
BID_RESPONSE_3=$(curl -s -X POST "$BASE_URL/auctions/$AUCTION_ID/bids" \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "'$IDEMPOTENCY_KEY_2'",
    "user_id": "'$USER_ID_2'",
    "amount": "900.00"
  }')

echo "$BID_RESPONSE_3" | jq '.' 2>/dev/null || echo "$BID_RESPONSE_3"

# Test 7: Get auction bids
echo ""
echo "7️⃣  Getting auction bids..."
BIDS_RESPONSE=$(curl -s "$BASE_URL/auctions/$AUCTION_ID/bids")
echo "$BIDS_RESPONSE" | jq '.' 2>/dev/null || echo "$BIDS_RESPONSE"

# Test 8: Get updated auction details (should show current bid)
echo ""
echo "8️⃣  Getting updated auction details..."
sleep 2  # Wait for pub/sub to process
UPDATED_AUCTION=$(curl -s "$BASE_URL/auctions/$AUCTION_ID")
echo "$UPDATED_AUCTION" | jq '.' 2>/dev/null || echo "$UPDATED_AUCTION"

# Test 9: Get user bids
echo ""
echo "9️⃣  Getting user bids..."
USER_BIDS=$(curl -s "$BASE_URL/users/$USER_ID/bids")
echo "$USER_BIDS" | jq '.' 2>/dev/null || echo "$USER_BIDS"

# Test 10: List all auctions
echo ""
echo "🔟 Listing all auctions..."
ALL_AUCTIONS=$(curl -s "$BASE_URL/auctions")
echo "$ALL_AUCTIONS" | jq '.' 2>/dev/null || echo "$ALL_AUCTIONS"

echo ""
echo "✨ API testing completed!"
echo ""
echo "🔍 Check Docker logs for pub/sub message processing:"
echo "   docker-compose logs auction-service"
echo "   docker-compose logs bid-service"