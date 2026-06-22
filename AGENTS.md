# Agents

## Tech Stack
- **Frontend:** Next.js 14+ (App Router), TypeScript, Tailwind CSS, shadcn/ui
- **Backend:** Go (Gin), PostgreSQL, Redis, RabbitMQ
- **AI:** Cloud LLM (GPT-4o/Gemini), Cloud ASR (Whisper)
- **FHIR:** HL7 R4 for SATUSEHAT integration
- **Deployment:** Docker, K8s

## Commands
```bash
# Frontend
pnpm dev        # Start dev server (localhost:3000)
pnpm build      # Production build
pnpm lint       # Run linter
pnpm typecheck  # TypeScript check

# Backend
go run ./cmd/api          # Start API server
go test ./...             # Run all tests
go vet ./...              # Static analysis
sqlc generate             # Generate Go code from SQL

# Database
pnpm db:migrate    # Run migrations
pnpm db:seed       # Seed demo data

# Docker
docker compose up  # Start all services locally
```

## Code Conventions
- **Go:** Standard layout (`cmd/`, `internal/`, `pkg/`), pgx + sqlc for DB
- **TypeScript:** Functional components, server components by default, `use client` only when needed
- **FHIR:** All RME data models align with SATUSEHAT FHIR R4 specs
- **Naming:** PascalCase for Go exports, camelCase for internal, kebab-case for files
- **DB:** Plural snake_case table names, `created_at`/`updated_at` on all tables

## Project Structure
```
apps/web/       — Next.js frontend
backend/        — Go API server
backend/internal/domain/    — Core business logic
backend/internal/handler/   — HTTP handlers
backend/internal/repository/ — DB layer
backend/internal/service/   — Service orchestration
backend/internal/satusehat/ — FHIR integration
backend/internal/ai/        — AI orchestration
infra/          — Docker, K8s, Terraform
```

## Key Decisions
- **Multi-tenant:** Single DB with `tenant_id` on all tables (row-level security)
- **AI-first:** AI documentation is core, not optional add-on
- **Bahasa Indonesia:** All UI/UX in Indonesian
- **Open Source:** AGPL license, monetize via managed cloud
