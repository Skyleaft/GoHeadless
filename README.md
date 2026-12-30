# GoHeadless CMS

A Headless CMS implementation built with Go Fiber and MongoDB, following Clean Architecture and SOLID principles.

## Features
- **Dynamic Collection Management**: Systematically define data structures (collections, fields, and access control policies).
  - **Editable Schemas**: Safely mutate collection definitions at any point without losing integrity (protects identifiers).
- **Advanced Field System**: 
  - Standard Inputs (Text, Numbers, Booleans, Relational bindings).
  - Chronological inputs including new strictly-validated `daterange` fields.
  - Recursive layouts via structural fields (Groups, Repeaters, Tabs, Grid).
- **Media & File Handling**: Dedicated file management API with on-the-fly Image-to-WebP compression.
- **Dynamic Content Engine**: Seamless CRUD operations directly matching the schemas you've outlined. Includes nested data preservation and validation.
- **Modern Admin Panel**: A SvelteKit SSR admin panel powered by Bun (`svelte-adapter-bun`), managed and proxied directly by the Go server in production.
- **SOLID Blueprint**:
    - **Single Responsibility (SRP)**: Handlers, Services, and Repositories are strictly segregated.
    - **Open/Closed (OCP)**: Field validation blocks can extend cleanly over time.
    - **Interface Segregation (ISP)**: Split abstractions like `CollectionWriter` vs `CollectionReader`.
    - **Dependency Inversion (DIP)**: Top-level domain structs hold no dependencies on physical drivers (MongoDB).

## Tech Stack
- **Go 1.25+**
- **Fiber v3** (Web Framework & Reverse Proxy)
- **MongoDB** (Storage)
- **Go Driver for MongoDB**
- **SvelteKit 2** (Admin Panel with SSR via `svelte-adapter-bun`)
- **Bun 1.x** (Frontend Package Manager, Builder & SSR Runtime)
- **Docker & Docker Compose** (Single-image Deployment)

## Directory Structure
```
/cmd/api            # Fiber app initialization & Bun SSR subprocess proxy
/internal
  /domain           # Domain entities & repository interfaces
  /collection       # Collection Manager (Service, Repo, Handler)
  /content          # Content Engine (Service, Repo, Handler)
  /platform         # MongoDB connectivity
/Panel              # Admin panel (SvelteKit SSR with Bun adapter)
/docs               # Swagger/Scalar API documentation
```

## Development Setup

### Prerequisites
- Go 1.25+
- Bun 1.x
- MongoDB

### Running the API
1. Ensure MongoDB is running (Default: `mongodb://localhost:27017`).
2. Set environment variables (Optional):
   - `MONGO_URI`: MongoDB connection string.
   - `DB_NAME`: Database name (default: `goheadless_cms`).
   - `PORT`: Public server port (default: `3000`).
   - `SSR_PORT`: Internal Bun SSR port when running built frontend (default: `3001`).
   - `WEB_DIR`: Directory containing built `svelte-adapter-bun` output (default: `./web`).
3. Run the application:
   ```bash
   go run cmd/api/main.go
   ```

### Running the Admin Panel
1. Navigate to the Panel directory:
   ```bash
   cd Panel
   ```
2. Install dependencies:
   ```bash
   bun install
   ```
3. Start the development server:
   ```bash
   bun dev
   ```
4. Build for production SSR (outputs to `Panel/build`):
   ```bash
   bun run build
   ```

## Docker Deployment

The project builds into a **single unified Docker image** containing the Go API binary and the SvelteKit Bun SSR server. No Nginx container is required.

### Quick Start
```bash
docker compose up --build -d
```

### Services
| Service | Description | Internal Port | External Port |
|---------|-------------|---------------|---------------|
| **MongoDB** | Database | 27017 | 27017 (`MONGO_PORT`) |
| **API** | Go backend + managed Bun SSR subprocess | 3000 (`PORT`) / 3001 (`SSR_PORT`) | 3030 (`APP_PORT`) |

### Access Points
- **Admin Panel**: http://localhost:3030/
- **API**: http://localhost:3030/api/v1/
- **API Docs**: http://localhost:3030/docs/

### Environment Variables
Create a `.env` file:
```env
MONGO_ROOT_USERNAME=admin
MONGO_ROOT_PASSWORD=your_secure_password
DB_NAME=goheadless_cms
PORT=3000
SSR_PORT=3001
APP_PORT=3030
MONGO_PORT=27017
WEB_DIR=./web
```

### Docker Commands
```bash
# View logs
docker compose logs -f

# Rebuild and restart
docker compose up --build -d

# Stop all services
docker compose down

# Stop and remove volumes (WARNING: deletes data)
docker compose down -v
```

See [DOCKER-README.md](DOCKER-README.md) for detailed documentation.

