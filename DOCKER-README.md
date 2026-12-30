# Docker Setup for GoHeadless CMS

This project runs GoHeadless CMS as a **single unified container** (Go API + SvelteKit static SPA) alongside **MongoDB**.

## Architecture

```
Request → Go Fiber (:3000)
           ├── /api/v1/* → REST API
           ├── /docs/*   → Swagger/Scalar API Docs
           ├── /uploads/* → Uploaded static files
           └── /*        → SvelteKit SPA (built with Bun, served from ./web)
```

## Quick Start

### 1. Build and Start All Services

```bash
docker compose up --build -d
```

### 2. Access the Application

- **Admin Panel**: http://localhost:3030/
- **API**: http://localhost:3030/api/v1/
- **API Docs**: http://localhost:3030/docs/
- **MongoDB**: localhost:27017

## Environment Variables

Create a `.env` file in the project root:

```env
# Database
MONGO_ROOT_USERNAME=admin
MONGO_ROOT_PASSWORD=your_secure_password
DB_NAME=goheadless_cms

# Server & Ports
PORT=3000             # Container internal port
APP_PORT=3030         # Host port (external access)
MONGO_PORT=27017
WEB_DIR=./web         # Directory containing built SvelteKit static files
```

## Docker Build Stages

The root `Dockerfile` performs a 3-stage build:

1. **`frontend-builder` (`oven/bun:1-alpine`)**: Installs dependencies and builds `Panel/` with `bun run build` into `build/`.
2. **`backend-builder` (`golang:1.26.1-alpine`)**: Compiles the Go server binary (`cmd/api/main.go`).
3. **Runtime (`alpine:3.19`)**: Copies the Go binary and built frontend (`./web`) into a single minimal image.

## Docker Commands

```bash
# Start all services
docker compose up -d

# Stop all services
docker compose down

# Stop and remove volumes (WARNING: deletes data)
docker compose down -v

# View logs
docker compose logs -f
docker compose logs -f api
docker compose logs -f mongodb

# Rebuild image
docker compose build api
```

## Ports

| Service | Internal Port | External Port | Description |
|---------|--------------|---------------|-------------|
| `api`   | 3000 (`PORT`) | 3030 (`APP_PORT`) | Unified Go API + SvelteKit SPA |
| `mongodb` | 27017 | 27017 (`MONGO_PORT`) | Database |
