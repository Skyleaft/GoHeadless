# Docker Setup for GoHeadless CMS

This project runs GoHeadless CMS as a **single unified container** (Go API + SvelteKit SSR powered by Bun) alongside **MongoDB**.

## Architecture

```
Request → Go Fiber (:3000)
           ├── /api/v1/*  → REST API
           ├── /docs/*    → Swagger/Scalar API Docs
           ├── /uploads/* → Uploaded static files
           └── /*         → Proxied to internal Bun SSR server (127.0.0.1:3001)
```

The Go server starts the built SvelteKit Bun SSR server (`./web/index.js`) as a managed subprocess on `127.0.0.1:${SSR_PORT}` and forwards non-API requests to it. On `SIGINT`/`SIGTERM`, both processes shut down cleanly.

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
PORT=3000             # Public container port (Go server)
SSR_PORT=3001         # Internal Bun SSR server port
APP_PORT=3030         # Host port (external access)
MONGO_PORT=27017
WEB_DIR=./web         # Directory containing built svelte-adapter-bun output
```

## Docker Build Stages

The root `Dockerfile` performs a 3-stage build:

1. **`frontend-builder` (`oven/bun:1-alpine`)**: Installs dependencies with `bun install --frozen-lockfile` and builds `Panel/` with `svelte-adapter-bun`.
2. **`backend-builder` (`golang:1.26.1-alpine`)**: Compiles the Go server binary (`cmd/api/main.go`).
3. **Runtime (`oven/bun:1-alpine`)**: Copies the Go binary and built SSR server (`./web`) into a single image.

## Ports

| Service | Internal Port | External Port | Description |
|---------|--------------|---------------|-------------|
| `api`   | 3000 (`PORT`) | 3030 (`APP_PORT`) | Unified Go API + proxied Bun SSR |
| `api` (internal) | 3001 (`SSR_PORT`) | N/A | SvelteKit Bun SSR subprocess |
| `mongodb` | 27017 | 27017 (`MONGO_PORT`) | Database |
