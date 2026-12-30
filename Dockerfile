# Stage 1: Build SvelteKit frontend with Bun
FROM oven/bun:1-alpine AS frontend-builder

WORKDIR /app/panel

# Copy dependency manifests first for better layer caching
COPY Panel/package.json Panel/bun.lock* ./

# Install dependencies
RUN bun install

# Copy frontend source code and build static SPA (outputs to build/)
COPY Panel/ ./
RUN bun run build

# Stage 2: Build Go API backend
FROM golang:1.26.1-alpine AS backend-builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy backend source code
COPY cmd/ ./cmd/
COPY docs/ ./docs/
COPY internal/ ./internal/

# Build the static Linux binary
RUN CGO_ENABLED=0 GOOS=linux go build -o main cmd/api/main.go

# Stage 3: Minimal production runtime image
FROM alpine:3.19

WORKDIR /app

# Install ca-certificates for HTTPS and tzdata for timezones
RUN apk --no-cache add ca-certificates tzdata

# Create uploads directory for runtime uploads
RUN mkdir -p /app/uploads

# Copy Go binary and built frontend static files
COPY --from=backend-builder /app/main .
COPY --from=frontend-builder /app/panel/build ./web

# Expose server port
EXPOSE 3000

# Environment variables
ENV PORT=3000
ENV MONGO_URI=mongodb://mongodb:27017
ENV DB_NAME=goheadless_cms
ENV WEB_DIR=./web

# Run the unified server (API + Docs + Uploads + SPA)
CMD ["./main"]
