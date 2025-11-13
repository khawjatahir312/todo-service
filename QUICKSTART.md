# Quick Start Guide

Get the Todo Service running in under 5 minutes.

## Prerequisites

Ensure you have installed:
- Go 1.23+
- Docker & Docker Compose
- curl (for testing)

## Step-by-Step Setup

### 1. Start Services

```bash
# Start MySQL, Redis, and LocalStack
make run
```

This will:
- Start MySQL on port 3306
- Start Redis on port 6379
- Start LocalStack (S3) on port 4566
- Run database migrations automatically
- Start the Go application on port 8080

### 2. Initialize S3 Bucket (in a new terminal)

```bash
./scripts/init-localstack.sh
```

### 3. Verify Health

```bash
curl http://localhost:8080/healthz
# Expected: {"status":"ok"}
```

## Try It Out

### Upload a File

```bash
# Create a test file
echo "My todo notes" > test.txt

# Upload it
curl -X POST http://localhost:8080/api/v1/upload \
  -F "file=@test.txt" \
  -H "Content-Type: multipart/form-data"

# Response: {"fileId":"<some-uuid>"}
```

### Create a Todo

```bash
# Replace <file-id> with the fileId from upload response
curl -X POST http://localhost:8080/api/v1/todo \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Complete the assignment",
    "dueDate": "2025-12-31T23:59:59Z",
    "fileId": "<file-id>"
  }'

# Response: Full todo item with generated UUID
```

### Verify in MySQL

```bash
docker exec -it todo-mysql mysql -utodo -ptodo todo -e "SELECT * FROM todo_items;"
```

### Verify in Redis Stream

```bash
docker exec -it todo-redis redis-cli XREAD COUNT 10 STREAMS todos 0
```

## Run Tests

```bash
# Unit tests
make test

# Benchmarks
make benchmark
```

## Stop Services

```bash
make docker-down

# Or clean everything including volumes
make clean
```

## Troubleshooting

### Port Already in Use
If ports 3306, 6379, 4566, or 8080 are already in use:
1. Stop conflicting services
2. Or modify ports in `docker-compose.yml`

### Migration Fails
Check MySQL is healthy:
```bash
docker ps
docker logs todo-migrate
```

### S3 Upload Fails
Ensure LocalStack bucket is created:
```bash
./scripts/init-localstack.sh
```

### Application Won't Start
Check environment variables:
```bash
cat .env
# Should match configs/.env.example
```

## Configuration

All configuration is in `.env` file (copy from `configs/.env.example`):

- `APP_PORT` - Application port (default: 8080)
- `MYSQL_DSN` - MySQL connection string
- `REDIS_ADDR` - Redis address
- `S3_ENDPOINT` - S3 endpoint (LocalStack)
- `S3_BUCKET` - S3 bucket name
- `S3_MAX_SIZE_BYTES` - Max file size (default: 10MB)
- `S3_ALLOWED_TYPES` - Allowed MIME types

## What's Happening Behind the Scenes?

1. **File Upload** → Validates file → Stores in S3 → Returns fileId
2. **Todo Creation** → Validates input → Saves to MySQL → Publishes to Redis Stream → Returns todo
3. **Redis Stream** → Other services can consume todo events from the `todos` stream

## Next Steps

- Check `ASSESSMENT_CHECKLIST.md` for full requirements compliance
- Read `README.md` for detailed documentation
- Explore the code starting from `cmd/server/main.go`
