# System Architecture

## High-Level Architecture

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

## Event Flow Diagram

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

## Service Communication Matrix

```mermaid
graph LR
    subgraph "Synchronous (REST)"
        Client --> Gateway
        Gateway --> AuctionService
        Gateway --> BidService
    end
    
    subgraph "Asynchronous (Pub/Sub)"
        BidService -.->|bid-submitted| PubSub
        PubSub -.->|event delivery| AuctionService
    end
    
    subgraph "Data Layer"
        AuctionService --> PostgreSQL
        BidService --> PostgreSQL
        BidService --> Redis
    end
```

## Data Flow Architecture

```mermaid
flowchart TD
    A[Create Auction] --> B[Store in PostgreSQL]
    B --> C[Set Status to Active]
    
    D[Place Bid] --> E{Check Idempotency}
    E -->|Exists| F[Return Cached Response]
    E -->|New| G[Validate Auction]
    G --> H[Store Bid]
    H --> I[Cache Response]
    H --> J[Publish Event]
    
    J --> K[Pub/Sub Topic]
    K --> L[Auction Service Subscriber]
    L --> M[Update Current Bid]
    M --> N[Send Real-time Updates]
    
    classDef process fill:#e3f2fd,stroke:#1976d2,stroke-width:2px
    classDef decision fill:#fff3e0,stroke:#f57c00,stroke-width:2px
    classDef storage fill:#f3e5f5,stroke:#7b1fa2,stroke-width:2px
    classDef event fill:#e8f5e8,stroke:#388e3c,stroke-width:2px
    
    class A,C,D,G,H,I,L,M,N process
    class E decision
    class B,F storage
    class J,K event
```

## Container Architecture

```mermaid
graph TB
    subgraph "Docker Network"
        subgraph "Application Services"
            Gateway[API Gateway<br/>gin-gonic]
            AuctionSvc[Auction Service<br/>gin-gonic + pub/sub]
            BidSvc[Bid Service<br/>gin-gonic + redis]
        end
        
        subgraph "Infrastructure"
            Postgres[(PostgreSQL 15<br/>auction_db)]
            Redis[(Redis 7<br/>Cache & Sessions)]
            PubSubEmu[Pub/Sub Emulator<br/>Google Cloud SDK]
        end
        
        Gateway --> AuctionSvc
        Gateway --> BidSvc
        AuctionSvc --> Postgres
        BidSvc --> Postgres
        BidSvc --> Redis
        BidSvc --> PubSubEmu
        AuctionSvc --> PubSubEmu
    end
    
    Internet[Internet] --> Gateway
    
    classDef app fill:#e1f5fe,stroke:#0277bd,stroke-width:2px
    classDef infra fill:#fce4ec,stroke:#c2185b,stroke-width:2px
    classDef external fill:#f1f8e9,stroke:#558b2f,stroke-width:2px
    
    class Gateway,AuctionSvc,BidSvc app
    class Postgres,Redis,PubSubEmu infra
    class Internet external
```