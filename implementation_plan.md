# Mango Prep — Full-Stack Tech Interview Prep Platform

Build a production-quality, open-source web platform that combines **timed Online Assessment (OA) practice** with **peer-to-peer mock interviews**, targeting students preparing for tech hiring rounds.

## User Review Required

> [!IMPORTANT]
> **Scope & Phasing**: This is a large project. The plan is structured as a **Phase 1 MVP** that is fully functional and deployable, followed by Phase 2 enhancements. Phase 1 alone is resume-worthy and user-facing. Please confirm you're happy with the Phase 1 scope before I begin.

> [!WARNING]
> **Code Execution Sandbox**: Running untrusted user code is the highest-risk component. The plan uses Docker with gVisor/seccomp profiles, resource limits, and network isolation. This is industry-standard but requires careful implementation. For Phase 1, we support **Python, JavaScript, Go, C++, and Java**.

> [!IMPORTANT]
> **Real-time Mock Interviews**: Phase 1 uses a **collaborative code editor via WebSocket** (no video/audio). Adding WebRTC video is a Phase 2 feature. Is text + shared editor sufficient for launch?

## Open Questions

1. **Auth provider**: Plan uses email/password with JWT. Do you also want OAuth (GitHub/Google) in Phase 1?
2. **Problem seeding**: Should I include a script to seed ~20 curated LeetCode-style problems, or do you want an admin panel to create them?
3. **Domain name**: Do you have a domain for Fly.io deployment, or should I use `mango-prep.fly.dev`?
4. **Paid features**: Is everything free-tier for now, or do you want a subscription stub?

---

## Architecture Overview

```
┌──────────────────────────────────────────────────────────┐
│                      Frontend (Vite + React + TS)        │
│  Monaco Editor │ OA Timer │ Mock Lobby │ Dashboard       │
└──────────┬───────────────────────┬───────────────────────┘
           │ REST (HTTPS)          │ WebSocket (WSS)
           ▼                      ▼
┌──────────────────────────────────────────────────────────┐
│                  API Server (Go + chi)                   │
│  Auth │ Problems │ OA Sessions │ Mock Matching │ WS Hub  │
└──────────┬──────────────┬────────────────────────────────┘
           │              │  gRPC / HTTP
           ▼              ▼
┌──────────────┐  ┌────────────────────────────────────────┐
│  PostgreSQL  │  │     Sandbox Worker (Go)                │
│  (pgx)       │  │  Docker API → run container per sub    │
└──────────────┘  │  gVisor + resource limits + timeout    │
                  └────────────────────────────────────────┘
```

### Key Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Router | `chi` | Lightweight, idiomatic Go, middleware-friendly |
| DB driver | `pgx` v5 | Best-in-class Go Postgres driver, connection pooling |
| Migrations | `goose` | Simple, SQL-based, CI-friendly |
| Auth | JWT (access + refresh) | Stateless, standard, easy to scale |
| Code editor | Monaco Editor | VS Code engine, best-in-class web editor |
| Real-time | gorilla/websocket | Battle-tested Go WebSocket library |
| Sandbox | Docker SDK for Go | Direct container lifecycle control |
| Frontend state | TanStack Query + Zustand | Query cache + minimal global state |
| Styling | Vanilla CSS + CSS Modules | Per your stack requirements |
| Testing | Go `testing` + Vitest + Playwright | Unit + integration + E2E |

---

## Proposed Changes

### Project Structure

```
mango-prep/
├── .github/
│   └── workflows/
│       ├── ci.yml                 # Lint, test, build
│       └── deploy.yml             # Fly.io deploy
├── cmd/
│   ├── api/
│   │   └── main.go                # API server entrypoint
│   └── worker/
│       └── main.go                # Sandbox worker entrypoint
├── internal/
│   ├── auth/                      # JWT, middleware, password hashing
│   ├── config/                    # Env-based configuration
│   ├── database/                  # Connection pool, migrations
│   ├── handler/                   # HTTP handlers (problems, oa, mock, users)
│   ├── middleware/                # CORS, rate-limit, logging, auth
│   ├── model/                     # Domain types (User, Problem, Submission...)
│   ├── repository/                # DB queries (pgx)
│   ├── service/                   # Business logic layer
│   ├── sandbox/                   # Docker sandbox client
│   ├── websocket/                 # WS hub, rooms, messages
│   └── testutil/                  # Test helpers, fixtures
├── migrations/
│   ├── 001_create_users.sql
│   ├── 002_create_problems.sql
│   ├── 003_create_submissions.sql
│   ├── 004_create_oa_sessions.sql
│   ├── 005_create_mock_sessions.sql
│   └── ...
├── sandbox/
│   └── runners/
│       ├── python/Dockerfile
│       ├── javascript/Dockerfile
│       ├── go/Dockerfile
│       ├── cpp/Dockerfile
│       └── java/Dockerfile
├── web/                           # React frontend
│   ├── public/
│   ├── src/
│   │   ├── api/                   # API client, types
│   │   ├── components/
│   │   │   ├── common/            # Button, Modal, Toast, Loading...
│   │   │   ├── editor/            # Monaco wrapper, language selector
│   │   │   ├── oa/                # Timer, problem panel, results
│   │   │   ├── mock/              # Lobby, room, feedback form
│   │   │   └── layout/            # Navbar, Sidebar, Footer
│   │   ├── hooks/                 # useAuth, useWebSocket, useTimer...
│   │   ├── pages/
│   │   │   ├── Landing.tsx
│   │   │   ├── Dashboard.tsx
│   │   │   ├── Problems.tsx
│   │   │   ├── ProblemDetail.tsx
│   │   │   ├── OASession.tsx
│   │   │   ├── MockLobby.tsx
│   │   │   ├── MockRoom.tsx
│   │   │   ├── Profile.tsx
│   │   │   └── Auth.tsx
│   │   ├── store/                 # Zustand stores
│   │   ├── styles/                # CSS Modules + global styles
│   │   ├── utils/                 # Formatting, constants
│   │   ├── App.tsx
│   │   └── main.tsx
│   ├── index.html
│   ├── vite.config.ts
│   ├── tsconfig.json
│   └── package.json
├── docker-compose.yml             # Postgres + API + Worker + Frontend
├── docker-compose.dev.yml         # Dev overrides (hot reload)
├── Dockerfile.api                 # Multi-stage Go build
├── Dockerfile.worker
├── fly.toml                       # API service
├── fly.worker.toml                # Worker machine
├── Makefile                       # dev, test, migrate, build, deploy
├── go.mod
├── go.sum
├── README.md
├── CONTRIBUTING.md
├── LICENSE                        # MIT
└── .env.example
```

---

### Component 1 — Database Schema & Migrations

#### [NEW] `migrations/001_create_users.sql`
```sql
-- Users table with bcrypt password hash, profile fields, stats
-- Fields: id (UUID), email, username, password_hash, display_name,
--         avatar_url, bio, created_at, updated_at
-- Unique constraints on email and username
```

#### [NEW] `migrations/002_create_problems.sql`
```sql
-- Problems table: id, title, slug, description (markdown), difficulty (enum),
--   tags (text[]), constraints, starter_code (jsonb per language),
--   editorial (markdown), created_by, created_at
-- Test cases table: id, problem_id, input, expected_output, is_hidden, order_index
```

#### [NEW] `migrations/003_create_submissions.sql`
```sql
-- Submissions: id, user_id, problem_id, language, code, status (enum),
--   runtime_ms, memory_kb, stdout, stderr, test_results (jsonb), created_at
-- Status enum: pending, running, accepted, wrong_answer, runtime_error,
--   time_limit, memory_limit, compilation_error
```

#### [NEW] `migrations/004_create_oa_sessions.sql`
```sql
-- OA sessions: id, user_id, title, duration_minutes, started_at, ended_at,
--   problems (array of problem_ids), status (in_progress, completed, expired)
-- OA results: id, session_id, problem_id, submission_id, score, solved_at
```

#### [NEW] `migrations/005_create_mock_sessions.sql`
```sql
-- Mock match queue: id, user_id, preferred_role (interviewer/interviewee/any),
--   difficulty_pref, topics (text[]), queued_at, matched_at, status
-- Mock sessions: id, interviewer_id, interviewee_id, problem_id,
--   scheduled_at, started_at, ended_at, status, room_code
-- Mock feedback: id, session_id, from_user_id, to_user_id,
--   communication_score, problem_solving_score, code_quality_score,
--   overall_score, comments, created_at
```

---

### Component 2 — Go Backend (API Server)

#### [NEW] `cmd/api/main.go`
- Load config from env, connect to Postgres, run migrations, start HTTP server
- Graceful shutdown with context cancellation

#### [NEW] `internal/config/config.go`
- Struct-based config loaded from environment variables
- Validation, defaults, and `.env` file support via `godotenv`

#### [NEW] `internal/database/postgres.go`
- pgx connection pool setup with health check
- Transaction helper functions

#### [NEW] `internal/auth/jwt.go`
- Access token (15 min) + refresh token (7 days)
- Token generation, validation, claims extraction
- Password hashing with bcrypt

#### [NEW] `internal/middleware/`
- `auth.go` — JWT extraction and validation middleware
- `cors.go` — CORS configuration for frontend origin
- `ratelimit.go` — Token bucket rate limiting per IP
- `logger.go` — Structured request logging (slog)
- `recovery.go` — Panic recovery

#### [NEW] `internal/handler/`
- `auth_handler.go` — POST `/api/auth/register`, `/api/auth/login`, `/api/auth/refresh`
- `user_handler.go` — GET/PUT `/api/users/me`, GET `/api/users/:id/stats`
- `problem_handler.go` — CRUD `/api/problems`, GET `/api/problems/:slug`
- `submission_handler.go` — POST `/api/submissions`, GET `/api/submissions/:id`
- `oa_handler.go` — POST `/api/oa/sessions`, GET `/api/oa/sessions/:id`, POST `/api/oa/sessions/:id/submit`
- `mock_handler.go` — POST `/api/mock/queue`, DELETE `/api/mock/queue`, GET `/api/mock/sessions/:id`
- `ws_handler.go` — Upgrade handler for `/api/ws/mock/:room_code`

#### [NEW] `internal/repository/`
- One file per entity, pure SQL queries via pgx
- Named queries, batch operations where appropriate

#### [NEW] `internal/service/`
- `problem_service.go` — Problem listing with filters, pagination
- `submission_service.go` — Submit code → call sandbox → save result
- `oa_service.go` — Create session, enforce timer, auto-submit on expiry
- `mock_service.go` — Queue matching algorithm (FIFO with preference matching), session lifecycle
- `sandbox_client.go` — HTTP client to communicate with sandbox worker

#### [NEW] `internal/websocket/`
- `hub.go` — Central hub managing all rooms
- `room.go` — Per-mock-session room with code sync, cursor positions, chat
- `client.go` — Per-connection client with read/write pumps
- Messages: `code_update`, `cursor_move`, `chat_message`, `run_code`, `code_result`

---

### Component 3 — Sandbox Worker

#### [NEW] `cmd/worker/main.go`
- Standalone HTTP server accepting execution requests
- Manages Docker container lifecycle

#### [NEW] `internal/sandbox/executor.go`
- Receives: `{ language, code, stdin, timeout_ms, memory_limit_mb }`
- Creates a temporary container from language-specific image
- Mounts code as read-only volume, captures stdout/stderr
- Enforces timeout (kill after N seconds), memory limit, no network
- Returns: `{ stdout, stderr, exit_code, runtime_ms, memory_kb }`

#### [NEW] `sandbox/runners/python/Dockerfile`
- Minimal Python 3.12 image, non-root user, read-only filesystem
- Similar Dockerfiles for JS (Node 20), Go 1.22, g++ 13, JDK 21

---

### Component 4 — React Frontend

#### [NEW] Vite + React + TypeScript project (`web/`)
- Initialize with `npx create-vite`
- Dependencies: `react-router-dom`, `@tanstack/react-query`, `zustand`, `@monaco-editor/react`, `axios`

#### [NEW] `web/src/styles/`
- `global.css` — CSS custom properties design system (dark theme, typography scale, spacing, colors)
- `*.module.css` — Component-scoped styles

#### Design System
- **Color palette**: Deep navy (#0a0e1a) base, electric blue (#3b82f6) primary, emerald (#10b981) success accents, warm amber (#f59e0b) for warnings
- **Typography**: Inter for UI, JetBrains Mono for code
- **Effects**: Subtle glassmorphism cards, smooth 200ms transitions, skeleton loaders
- **Layout**: Responsive grid, collapsible sidebar on mobile

#### Key Pages

| Page | Route | Description |
|------|-------|-------------|
| Landing | `/` | Hero, features, CTA — animated gradient background |
| Auth | `/auth` | Login/register toggle with form validation |
| Dashboard | `/dashboard` | Stats cards, recent activity, quick actions |
| Problems | `/problems` | Filterable/searchable problem list with difficulty badges |
| Problem Detail | `/problems/:slug` | Split-pane: description + Monaco editor, run/submit |
| OA Session | `/oa/:id` | Countdown timer, multi-problem navigation, auto-submit |
| Mock Lobby | `/mock` | Queue status, match preferences, active sessions |
| Mock Room | `/mock/:code` | Split-pane collaborative editor + chat panel |
| Profile | `/profile/:username` | Stats, submission history, mock feedback |

---

### Component 5 — Docker & DevEx

#### [NEW] `docker-compose.yml`
```yaml
services:
  postgres:
    image: postgres:16-alpine
    volumes: [pgdata:/var/lib/postgresql/data]
    environment: [POSTGRES_DB, POSTGRES_USER, POSTGRES_PASSWORD]
  
  api:
    build: { dockerfile: Dockerfile.api }
    depends_on: [postgres]
    ports: ["8080:8080"]
  
  worker:
    build: { dockerfile: Dockerfile.worker }
    volumes: [/var/run/docker.sock:/var/run/docker.sock]  # DinD
    privileged: false  # Use docker socket, not DinD
  
  web:
    build: { context: ./web }
    ports: ["3000:3000"]
```

#### [NEW] `Makefile`
- `make dev` — docker-compose up with hot reload
- `make test` — run Go + JS tests
- `make migrate` — run goose migrations
- `make lint` — golangci-lint + eslint
- `make build` — production builds
- `make deploy` — fly deploy

#### [NEW] `.env.example`
- All required environment variables documented

---

### Component 6 — CI/CD

#### [NEW] `.github/workflows/ci.yml`
- **Triggers**: push to main, PRs
- **Jobs**:
  - `lint` — golangci-lint, eslint, prettier
  - `test-backend` — Go tests with Postgres service container
  - `test-frontend` — Vitest unit tests
  - `build` — Docker image builds (verify they succeed)

#### [NEW] `.github/workflows/deploy.yml`
- **Triggers**: push to main (after CI passes)
- Deploy API and worker to Fly.io via `flyctl`

---

### Component 7 — Fly.io Deployment

#### [NEW] `fly.toml`
- API server config: 256MB RAM, shared-cpu-1x
- Health check on `/api/health`
- Postgres as Fly Postgres app (managed)

#### [NEW] `fly.worker.toml`
- Worker machine with Docker socket access
- Scaled independently from API

---

### Component 8 — Documentation

#### [NEW] `README.md`
- Project overview with screenshots
- Architecture diagram
- Quick start guide (docker-compose)
- API documentation link
- Contributing guidelines
- Tech stack badges

#### [NEW] `CONTRIBUTING.md`
- Development setup, coding standards, PR process

#### [NEW] `LICENSE`
- MIT License

---

## Phase 1 MVP Scope (What we build now)

| Feature | Details |
|---------|---------|
| **Auth** | Register, login, JWT refresh, protected routes |
| **Problem Bank** | 20 seeded problems, list with filters, detail view |
| **Code Execution** | Submit code in 5 languages, run against test cases |
| **OA Mode** | Timed sessions (30/60/90 min), multi-problem, auto-submit |
| **Mock Matching** | Queue with preferences, FIFO matching |
| **Mock Room** | Real-time collaborative editor + chat via WebSocket |
| **Mock Feedback** | Post-session rating and comments |
| **Dashboard** | Personal stats, submission history, mock history |
| **DevEx** | Docker Compose, Makefile, CI pipeline |
| **Deployment** | Fly.io config, production Dockerfiles |

## Phase 2 (Future — not built now)

- WebRTC video/audio in mock rooms
- OAuth (GitHub, Google)
- Admin panel for problem management
- Leaderboard and rating system (ELO)
- Problem recommendations (ML-based)
- Contest mode (competitive OA with rankings)
- Mobile-responsive PWA

---

## Verification Plan

### Automated Tests
```bash
# Backend unit + integration tests (with Postgres testcontainer)
make test-backend

# Frontend unit tests
cd web && npx vitest run

# Lint everything
make lint

# Build Docker images
docker-compose build
```

### Manual Verification
1. `docker-compose up` → full stack runs locally
2. Register a user, login, verify JWT flow
3. Browse problems, submit code, verify execution
4. Start an OA session, solve problems under timer
5. Queue for mock match (two browser tabs), verify matching
6. Collaborative editing in mock room works in real-time
7. Submit feedback after mock session
8. Dashboard shows accurate stats

### CI Verification
- Push to GitHub → CI passes (lint, test, build)
- Merge to main → deploy workflow triggers
