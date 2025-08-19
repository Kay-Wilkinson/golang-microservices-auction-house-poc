# Auction Platform - Microservices PoC

A proof-of-concept auction platform built with Go microservices, demonstrating event-driven architecture with pub/sub messaging and idempotent request handling.

## Architecture

### System Overview

```mermaid
graph TB
    Client[Client Application] --> Gateway[API Gateway<br/>:8080]
    
    Gateway --> AuctionService[Auction Service<br/>:8081]
    Gateway --> BidService[Bid Service<br/>:8082]
    
    AuctionService --> PostgresA[(PostgreSQL<br/>Auctions DB)]
    BidService --> PostgresB[(PostgreSQL<br/>Bids DB)]
    
    BidService --> Redis[(Redis<br/>Idempotency Store)]
    
    BidService --> PubSub[Google Pub/Sub<br/>Emulator :8085]
    AuctionService --> PubSub
    
    PubSub --> Topic1[bid-submitted<br/>Topic]
    Topic1 --> Sub1[auction-bid-updates<br/>Subscription]
    Sub1 --> AuctionService
    
    classDef service fill:#e1f5fe,stroke:#01579b,stroke-width:2px
    classDef database fill:#f3e5f5,stroke:#4a148c,stroke-width:2px
    classDef messaging fill:#e8f5e8,stroke:#1b5e20,stroke-width:2px
    classDef client fill:#fff3e0,stroke:#e65100,stroke-width:2px
    
    class Gateway,AuctionService,BidService service
    class PostgresA,PostgresB,Redis database
    class PubSub,Topic1,Sub1 messaging
    class Client client
```

### Services
- **API Gateway** (`:8080`) - Single entry point, request routing
- **Auction Service** (`:8081`) - Manages auction lifecycle and processes bid events
- **Bid Service** (`:8082`) - Handles bid submissions with idempotency

### Infrastructure
- **PostgreSQL** - Transactional data storage
- **Redis** - Caching and idempotency store
- **Google Pub/Sub Emulator** - Event messaging between services

### Key Features
- ✅ **Idempotent bid handling** - Prevents duplicate bids using client-provided keys
- ✅ **Event-driven updates** - Pub/sub messaging for real-time auction updates
- ✅ **Microservices architecture** - Independent, scalable services
- ✅ **Docker containerization** - Easy local development setup

## Quick Start

### Prerequisites
- Docker and Docker Compose
- curl (for testing)
- jq (optional, for JSON formatting)

### Start the Platform
```bash
./scripts/start.sh
```

### Test the API
```bash
./scripts/test-api.sh
```

## API Endpoints

### Auctions
- `POST /api/v1/auctions` - Create auction
- `GET /api/v1/auctions` - List auctions
- `GET /api/v1/auctions/{id}` - Get auction details
- `PUT /api/v1/auctions/{id}/status` - Update auction status

### Bids
- `POST /api/v1/auctions/{id}/bids` - Place bid (requires idempotency_key)
- `GET /api/v1/auctions/{id}/bids` - Get auction bids
- `GET /api/v1/users/{id}/bids` - Get user bids

## Example Usage

### Create an Auction
```bash
curl -X POST http://localhost:8080/api/v1/auctions \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Vintage Camera",
    "description": "Rare 1960s camera",
    "start_time": "2024-01-01T10:00:00Z",
    "end_time": "2024-01-01T18:00:00Z",
    "min_bid": "100.00"
  }'
```

### Place a Bid (Idempotent)
```bash
curl -X POST http://localhost:8080/api/v1/auctions/{auction_id}/bids \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "unique-key-12345",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "amount": "150.00"
  }'
```

## Technical Highlights

### Idempotency Implementation
- Client-provided `idempotency_key` for each bid
- Redis-based deduplication with TTL
- Database constraints as fallback protection
- Cached responses for duplicate requests

### Event-Driven Architecture
- Bid submissions trigger `bid-submitted` events
- Auction service consumes events to update highest bid
- Loose coupling between services
- Horizontal scalability ready

### Event Flow
```mermaid
sequenceDiagram
    participant C as Client
    participant G as API Gateway
    participant B as Bid Service
    participant R as Redis
    participant P as Pub/Sub
    participant A as Auction Service
    participant DB as PostgreSQL

    C->>G: POST /api/v1/auctions/{id}/bids
    G->>B: Forward bid request
    
    B->>R: Check idempotency key
    alt Key exists
        R-->>B: Return cached response
        B-->>G: Return existing bid
        G-->>C: 200 OK (idempotent)
    else New request
        B->>DB: Validate auction & create bid
        DB-->>B: Bid created
        B->>R: Cache response with TTL
        B->>P: Publish bid-submitted event
        B-->>G: Return new bid
        G-->>C: 201 Created
        
        P->>A: Consume bid-submitted event
        A->>DB: Update auction current_bid
        A-->>P: Ack message
    end
```

### Pub/Sub Flow
1. Client submits bid → Bid Service
2. Bid Service validates and stores bid
3. Bid Service publishes `bid-submitted` event
4. Auction Service consumes event
5. Auction Service updates current highest bid

## Development

### View Logs
```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f auction-service
docker-compose logs -f bid-service
```

### Stop Platform
```bash
docker-compose down
```

### Rebuild Services
```bash
docker-compose up --build
```

## Database Schema

### Users
- `id` (UUID, PK)
- `email` (VARCHAR, UNIQUE)
- `created_at` (TIMESTAMP)

### Auctions
- `id` (UUID, PK)
- `title`, `description` (VARCHAR, TEXT)
- `start_time`, `end_time` (TIMESTAMP)
- `min_bid`, `current_bid` (DECIMAL)
- `current_winner_id` (UUID, FK)
- `status` (ENUM: pending, active, ended, cancelled)

### Bids
- `id` (UUID, PK)
- `auction_id` (UUID, FK)
- `user_id` (UUID, FK)
- `amount` (DECIMAL)
- `idempotency_key` (VARCHAR, UNIQUE)
- `created_at` (TIMESTAMP)

## Sample Data

The platform includes sample users and an auction for immediate testing:
- User 1: `550e8400-e29b-41d4-a716-446655440000`
- User 2: `550e8400-e29b-41d4-a716-446655440001`
- Sample auction: "Vintage Camera" with $50 minimum bid

## Documentation

For detailed architectural diagrams and technical documentation, see:
- [Architecture Documentation](docs/architecture.md) - Comprehensive system diagrams and data flows