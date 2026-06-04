# Tech Stack & Build System

## Core Stack

### Frontend
- **Framework:** React (Vite + TypeScript strict mode)
- **Language:** TypeScript (strict mode)
- **UI Library:** React (functional components)
- **Styling:** Tailwind CSS
- **Linting/Formatting:** ESLint + Prettier

### Backend
- **Language:** Golang
- **Architecture:** Modular REST API
- **Database:** PostgreSQL (port 5433)
- **Cache/Queue:** Redis
- **File Storage:** S3-compatible object storage
- **Migration Tool:** golang-migrate or goose

## Frontend Strategy

- SPA with React Router for client-side routing
- Feature-oriented folder structure
- API calls via TanStack Query to Golang backend
- Zod for client-side validation matching backend schemas

## Key Libraries (Frontend)

| Concern | Library |
|---------|---------|
| Schema validation | Zod |
| Forms | React Hook Form (+ Zod resolver) |
| Client state | Zustand (when needed) |
| Async data/caching | TanStack Query |
| Tables | TanStack Table (for complex data grids) |
| Date handling | date-fns |
| Class utilities | clsx, tailwind-merge |
| Routing | React Router v6 |
| Charts | Recharts or similar |

## Key Libraries (Backend - Golang)

| Concern | Library |
|---------|---------|
| HTTP Router | chi or gin |
| Database | pgx (PostgreSQL driver) |
| ORM/Query | sqlc or GORM |
| Migration | golang-migrate or goose |
| Validation | go-playground/validator |
| JWT Auth | golang-jwt |
| Redis | go-redis |
| File Storage | aws-sdk-go-v2 (S3) |
| Job Queue | asynq or machinery |
| Logging | zerolog or zap |
| Config | viper or envconfig |

## Architecture Patterns

### Frontend
- Feature-oriented folder structure under `src/features/`
- Shared UI in `src/components/ui/` and `src/components/shared/`
- API client layer in `src/lib/api/`
- Route-level error boundaries and loading states
- All mutations via TanStack Query + REST API calls

### Backend (Golang)
- Clean Architecture: handler → service → repository
- Feature-oriented package structure under `internal/`
- Shared middleware for auth, logging, CORS, rate limiting
- Domain logic isolated from HTTP layer
- Three-way matching logic (PO/GRN/Invoice) as domain service
- Database transactions for multi-step operations

## Common Commands

```bash
# Frontend
cd frontend
npm install
npm run dev
npm run build
npm run lint
npx tsc --noEmit

# Backend
cd backend
go mod tidy
go run cmd/server/main.go
go build -o bin/server cmd/server/main.go
go test ./...
golangci-lint run

# Database migrations
migrate -path migrations -database "postgresql://postgres:admin@127.0.0.1:5433/postgres?sslmode=disable" up
```

## Dependency Rules

- Prefer well-maintained, popular, stable libraries
- Every new dependency must have clear justification
- Do not add libraries casually or for trivial gains
- Check existing deps before introducing new ones
- Use exact/pinned versions
- Native platform features preferred when sufficient
- For Golang: prefer stdlib where possible, minimize external dependencies
