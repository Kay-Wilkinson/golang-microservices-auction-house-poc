#!/bin/bash

# Start the auction platform locally

echo "🚀 Starting Auction Platform..."

# Check if Docker is running
if ! docker info >/dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker first."
    exit 1
fi

# Stop any existing containers
echo "🧹 Stopping existing containers..."
docker-compose down

# Pull/build images and start services
echo "🏗️  Building and starting services..."
docker-compose up --build -d

# Wait for services to be ready
echo "⏳ Waiting for services to start..."
sleep 10

# Check service health
echo "🔍 Checking service health..."

services=("postgres:5432" "redis:6379" "pubsub-emulator:8085")
for service in "${services[@]}"; do
    IFS=':' read -r name port <<< "$service"
    if docker-compose exec -T $name echo "OK" >/dev/null 2>&1; then
        echo "✅ $name is running"
    else
        echo "❌ $name is not responding"
    fi
done

# Wait for application services
sleep 5

# Test API endpoints
echo "🧪 Testing API endpoints..."

# Test gateway health
if curl -sf http://localhost:8080/health >/dev/null; then
    echo "✅ API Gateway is healthy"
else
    echo "❌ API Gateway is not responding"
fi

# Test auction service health
if curl -sf http://localhost:8081/health >/dev/null; then
    echo "✅ Auction Service is healthy"
else
    echo "❌ Auction Service is not responding"
fi

# Test bid service health
if curl -sf http://localhost:8082/health >/dev/null; then
    echo "✅ Bid Service is healthy"
else
    echo "❌ Bid Service is not responding"
fi

echo ""
echo "🎉 Auction Platform is running!"
echo ""
echo "📝 Available endpoints:"
echo "   • API Gateway: http://localhost:8080"
echo "   • Auction Service: http://localhost:8081"
echo "   • Bid Service: http://localhost:8082"
echo ""
echo "📚 API Documentation:"
echo "   • GET    /api/v1/auctions              - List auctions"
echo "   • POST   /api/v1/auctions              - Create auction"
echo "   • GET    /api/v1/auctions/{id}         - Get auction details"
echo "   • POST   /api/v1/auctions/{id}/bids    - Place bid (with idempotency_key)"
echo "   • GET    /api/v1/auctions/{id}/bids    - Get auction bids"
echo "   • GET    /api/v1/users/{id}/bids       - Get user bids"
echo ""
echo "🔧 Infrastructure:"
echo "   • PostgreSQL: localhost:5432"
echo "   • Redis: localhost:6379"
echo "   • Pub/Sub Emulator: localhost:8085"
echo ""
echo "📊 To view logs: docker-compose logs -f [service-name]"
echo "🛑 To stop: docker-compose down"