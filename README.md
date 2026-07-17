# Mango Prep ⚡

Mango Prep is a full-stack, open-source technical interview preparation platform. It bridges the gap between individual practice and real-world interviews by combining **timed Online Assessments (OA) simulation** with **peer-to-peer live mock interviews**.

---

## Key Features

- **🛡️ Secure Code Sandbox**: Runs user code in resource-constrained, isolated Docker containers (supporting Python, JavaScript, Go, C++, and Java) with timeouts, network isolation, and memory caps.
- **⏱️ Online Assessment (OA) Practice**: Simulates real corporate hackathons or screening rounds with countdown timers, multi-problem workflows, auto-expirations, and grading results.
- **👥 Peer-to-Peer Mock matching**: A queue-based matching engine (FIFO with role & difficulty preferences) pairing candidates and interviewers.
- **🔌 Real-time Collaboration**: Live rooms containing synchronized Monaco code editors and chat timelines powered by WebSockets.
- **📊 Metric Analytics**: Dashboards aggregating user submission statistics, acceptance ratios, rating timelines, and construct peer feedbacks.

---

## Architecture Overview

```
                        ┌───────────────────────────────┐
                        │      React (Vite + TS)        │
                        │   Monaco Editor / Timer       │
                        └──────────────┬────────────────┘
                                       │ WS & REST
                                       ▼
                        ┌───────────────────────────────┐
                        │     Go API Server (chi)       │
                        │    Auth / Matching / Hub      │
                        └────────┬──────────────┬───────┘
                                 │              │ gRPC/HTTP
                                 ▼              ▼
                        ┌──────────────┐ ┌──────────────┐
                        │  PostgreSQL  │ │ Sandbox      │
                        │   Database   │ │ Worker (Go)  │
                        └──────────────┘ └──────┬───────┘
                                                │ Docker API
                                                ▼
                                         [ isolated-env ]
```

---

## Tech Stack

- **Frontend**: React (TypeScript), Vite, Zustand, TanStack Query, CSS Modules
- **Backend**: Go (Golang), Chi Router, PGX Connection Pool
- **Database**: PostgreSQL (Migrations using Goose)
- **Real-time**: Gorilla WebSockets
- **Execution**: Docker Engine SDK (gVisor ready)
- **Deployment**: Fly.io (isolated worker VM + API VM)

---

## Quick Start (Local Development)

To start the entire platform locally with hot-reloading enabled, ensure you have **Docker Compose** installed, then run:

```bash
# 1. Clone the repository
git clone https://github.com/mango-prep/mango-prep.git
cd mango-prep

# 2. Build and start services
make dev
```

The services will spin up on:
- Frontend Client: [http://localhost:5173](http://localhost:5173)
- API Server: [http://localhost:8080](http://localhost:8080)
- Sandbox Worker: [http://localhost:8081](http://localhost:8081)

To seed the database with sample problems:
```bash
make dev-db
make migrate
make seed
```

---

## Verification & Testing

Verify that all unit and integration tests are passing using the Makefile command:

```bash
# Run Go unit tests and frontend vitest suite
make test
```

---

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
