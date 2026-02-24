# CommandPlane

A lightweight, self-hosted Docker PaaS with blue-green deployments.

## Features

- **Project-based architecture** - Organize services by project
- **Environment management** - Dev, Staging, Production, Custom environments
- **Environment variable inheritance** - Base vars inherited by all environments
- **Blue-green deployments** - Zero-downtime production deployments with instant rollback
- **Built-in reverse proxy** - Caddy-powered with auto SSL
- **Service isolation** - Docker networks per environment
- **CLI tool** - `commandplane deploy` for CI/CD integration

## Stack

- **Backend**: Go (single binary)
- **Frontend**: Next.js + shadcn/ui (dark mode)
- **Database**: PostgreSQL
- **Proxy**: Caddy (auto SSL via Let's Encrypt)
- **Runtime**: Docker (no Kubernetes)

## Quick Start

### Prerequisites

- Docker & Docker Compose
- Go 1.22+ (for development)
- Node.js 20+ (for frontend development)

### Production Setup

1. Clone the repository
2. Copy environment config:
   ```bash
   cp .env.example .env
   # Edit .env and set JWT_SECRET
   ```
3. Start all services:
   ```bash
   docker compose up -d
   ```
4. Access the admin panel at http://localhost:3001
5. Register your account and start deploying!

### Development Setup

Start dependencies only:
```bash
docker compose -f docker-compose.dev.yml up -d
```

Run backend:
```bash
cd backend
cp .env.example .env
go run ./cmd/server
```

Run frontend:
```bash
cd frontend
npm install
npm run dev
```

## CLI Usage

```bash
# Install CLI globally
npm install -g commandplane

# Login to your instance
commandplane login --url http://your-server:8080

# Initialize a project
commandplane init

# Deploy to staging
commandplane deploy --env staging

# Deploy to production (blue-green)
commandplane deploy --env production

# Deploy a specific image
commandplane deploy --env production --image myapp:v1.2.3
```

## Architecture

```
commandplane/
├── backend/        # Go API server
├── frontend/       # Next.js admin panel
├── cli/            # npm CLI tool
├── caddy/          # Caddy proxy config
└── docker-compose.yml
```

## Deployment Flow

1. Developer runs `commandplane deploy --env production`
2. CLI reads `commandplane.json` and calls the API
3. Backend:
   - Pulls Docker image
   - Creates container in opposite blue/green slot
   - Runs health checks
   - Updates Caddy proxy to point to new slot
   - Removes old container (if health checks pass)
4. Zero downtime deployment complete

## Environment Variable Inheritance

```
Base Environment:
  DATABASE_HOST=db
  REDIS_HOST=redis
  APP_NAME=myapp

Production (inherits base + overrides):
  NODE_ENV=production
  DATABASE_HOST=prod-db  ← overrides base

Staging (inherits base + overrides):
  NODE_ENV=staging
```

## Blue-Green Deployments

Production environments use blue-green deployments automatically:
- Two container slots: `blue` and `green`
- Traffic always points to active slot
- New deployments go to inactive slot
- After health check passes, traffic switches
- Instant rollback available via UI or CLI

## Security

- JWT authentication with 7-day token expiry
- Role-based access (Owner, Admin, Dev)
- Service isolation via Docker networks
- Encrypted secrets storage (marked as `is_secret`)
- Rate limiting on API endpoints
- Auto SSL via Let's Encrypt (Caddy)

## License

MIT
