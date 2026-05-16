# OpenClaw Lab Dashboard

A local-first Go application for tracking AI experiments and skill security reviews.

## Stack
- **Backend**: Go 1.24+
- **Database**: PostgreSQL 16+
- **Frontend**: templ + HTMX + Tailwind CSS

## Prerequisites
- [Go](https://go.dev/doc/install)
- [Docker & Docker Compose](https://docs.docker.com/get-docker/)
- [templ](https://templ.guide/quick-start/installation/) (for development)

## Getting Started

1. **Initialize Database**
   ```bash
   docker-compose up -d
   ```

2. **Configure Environment**
   ```bash
   cp .env.example .env
   ```

3. **Install Dependencies**
   ```bash
   cd app
   go mod tidy
   ```

4. **Run Migrations**
   (Manual application of SQL files in `migrations/` for now)

5. **Start Server**
   ```bash
   go run cmd/server/main.go
   ```

## Documentation
See [app/docs/](docs/) for system rules, PRD, and database schema.
