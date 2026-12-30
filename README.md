# GoHeadless CMS

A Headless CMS implementation built with Go Fiber and MongoDB, following Clean Architecture and SOLID principles.

## Features
- **Dynamic Collection Management**: Systematically define data structures (collections, fields, groups, and access control policies).
  - **Editable Schemas**: Safely mutate collection definitions at any point without losing integrity (protects identifiers).
  - **Collection Groups**: Organize collections into named groups (e.g. `Blog`, `E-Commerce`, `Marketing`) across the sidebar and `/collections` view with filter pills, grouped card sections, and a group column.
- **Collection Templates & AI Context**:
  - **ZIP Import / Export**: Package selected collection schemas and optional sample records into portable `.zip` templates (`manifest.json`, `collections/<slug>.json`, `records/<slug>.json`).
  - **Starter Presets**: One-click install or download built-in templates (**Article & Blog App**, **Product Catalog**).
  - **AI Context (`AI_CONTEXT.md`)**: Auto-bundled in exported ZIPs and downloadable/copyable per template or selection (endpoints, field tables, TypeScript interfaces, sample JSON, field type reference).
  - **AI Generator Guide (`goheadless-template-ai-guide.md`)**: Downloadable specification teaching AI assistants how to generate a valid, import-ready `template.zip`.
- **System Configuration**:
  - Centralized admin settings (`/admin/settings`) for site identity & brand assets (logo upload, favicon), live-previewed theme settings (mode, primary brand color, corner radius, default collapsed sidebar), API & maintenance controls, media upload limits, and security policies.
- **Advanced Field System**: 
  - Standard Inputs (Text, Textarea, Numbers, Booleans, Relational bindings).
  - **Rich Text (`richtext`)**: Integrated [Edra](https://edra.tsuzat.com/) editor (Svelte 5 + Tiptap) with toolbar, `/` slash commands, syntax-highlighted code blocks, callouts, tables, links, and image uploads.
  - Chronological inputs including strictly-validated `daterange` fields.
  - Recursive layouts via structural fields (Groups, Repeaters, Tabs, Grid).
- **Media & File Handling**: Dedicated file management API with on-the-fly Image-to-WebP compression.
- **Dynamic Content Engine**: Seamless CRUD operations directly matching the schemas you've outlined. Includes nested data preservation and validation.
- **Modern Responsive Admin Panel**: A mobile-friendly SvelteKit SSR admin panel powered by Bun (`svelte-adapter-bun`), with slide-in mobile navigation drawer, managed and proxied directly by the Go server in production.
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
  /apierr           # Structured HTTP error helpers
  /auth             # Users, roles, JWT auth & admin endpoints
  /collection       # Collection Manager (Service, Repo, Handler)
  /content          # Content Engine (Service, Repo, Handler, query builder)
  /domain           # Domain entities & repository interfaces
  /middleware       # Auth & RBAC middleware
  /platform         # MongoDB connectivity
  /settings         # System Configuration (Service, Repo, Handler)
  /setup            # Initial superadmin setup flow
  /template         # Collection Template ZIP import/export, presets & AI context
  /upload           # Media upload API & WebP conversion
/Panel              # Admin panel (SvelteKit SSR with Bun adapter)
/docs               # Swagger/Scalar API documentation
```

## Key API Endpoints

### System Configuration
| Method | Endpoint | Access | Description |
|--------|----------|--------|-------------|
| `GET` | `/api/v1/settings/public` | Public | Site branding, theme settings, API docs & maintenance flags |
| `GET` | `/api/v1/admin/settings` | Superadmin | Get full system configuration |
| `PUT` | `/api/v1/admin/settings` | Superadmin | Validate and update system configuration |
| `POST` | `/api/v1/admin/settings/reset` | Superadmin | Reset configuration to defaults |

### Collection Templates & AI Context
| Method | Endpoint | Access | Description |
|--------|----------|--------|-------------|
| `GET` | `/api/v1/admin/templates/export` | Superadmin | Export selected collections (`?slugs=&include_records=&name=&group=`) as `.zip` |
| `POST` | `/api/v1/admin/templates/import` | Superadmin | Import a `.zip` template (`file`, `mode`, `group_override`, `include_records`) |
| `GET` | `/api/v1/admin/templates/presets` | Superadmin | List built-in starter templates |
| `GET` | `/api/v1/admin/templates/presets/:id/download` | Superadmin | Download a starter template as `.zip` |
| `POST` | `/api/v1/admin/templates/presets/:id/install` | Superadmin | Install a starter template with sample records |
| `GET` | `/api/v1/admin/templates/ai-context` | Superadmin | Export `AI_CONTEXT.md` for selected collections |
| `GET` | `/api/v1/admin/templates/presets/:id/ai-context` | Superadmin | Download `AI_CONTEXT.md` for a starter preset |
| `GET` | `/api/v1/admin/templates/ai-guide` | Superadmin | Download `goheadless-template-ai-guide.md` (ZIP generator spec for AI) |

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

