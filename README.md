# PayFlow — Event-Driven Microservices Payment & Digital Wallet

PayFlow is a full-stack microservices portfolio project built with **Go**, **PostgreSQL**, **RabbitMQ**, and **Next.js**. It demonstrates industry-standard distributed system patterns including database-per-service isolation, clean `internal/` layered architecture, JWT authentication, atomic financial transactions with row-level locking, indexed pagination, asynchronous event-driven messaging, CORS-enabled APIs, and Docker containerization.

---

## Architecture Overview

PayFlow separates identity management, ledger/wallet operations, and notifications into three independent Go services communicating asynchronously via RabbitMQ, paired with a Next.js web dashboard.

```text
                           ┌──────────────────────────┐
                           │   Next.js Web Dashboard  │
                           │    (App Router :3000)    │
                           └────────────┬─────────────┘
                                        │
                 ┌──────────────────────┴──────────────────────┐
                 │                                             │
                 ▼                                             ▼
    ┌─────────────────────────┐                   ┌─────────────────────────┐
    │      auth-service       │                   │     wallet-service      │
    │     (Go / Gin :8081)    │                   │     (Go / Gin :8082)    │
    └────────────┬────────────┘                   └───────┬──────────┬──────┘
                 │                                        │          │
                 ▼                                        ▼          │ Publish
    ┌─────────────────────────┐              ┌───────────────────┐   │ (TOPUP / TRANSFER)
    │    auth_db (Postgres)   │              │wallet_db(Postgres)│   ▼
    │        Port 5433        │              │    Port 5434      │ ┌───────────────────┐
    └─────────────────────────┘              └───────────────────┘ │     RabbitMQ      │
                                                                   │ queue:            │
                                                                   │ wallet_events     │
                                                                   │ :5672 / UI :15672 │
                                                                   └─────────┬─────────┘
                                                                             │ Consume
                                                                             ▼
                                                                ┌─────────────────────────┐
                                                                │  notification-service   │
                                                                │  (Go Background Worker) │
                                                                └─────────────────────────┘
```

### Key Architectural Highlights
- **Database-per-Service Isolation:** `auth-service` (`auth_db`) and `wallet-service` (`wallet_db`) own their own PostgreSQL instances to enforce loose coupling.
- **Clean `internal/` Layered Architecture:** All Go services organize code under `internal/` (`config`, `database`, `broker`/`consumer`, `middleware`, `model`, `repository`, `handler`) following standard Go project conventions and separation of concerns.
- **Financial Consistency & Concurrency Safety:** Top-ups and transfers run inside explicit SQL transactions (`db.Begin()` + `defer tx.Rollback()`) with PostgreSQL row-level locking (`SELECT ... FOR UPDATE`) to prevent race conditions and double-spending.
- **Database Indexing:** Composite indexes on `(from_user_id, created_at DESC)` and `(to_user_id, created_at DESC)` optimize paginated transaction history queries.
- **Event-Driven Notifications:** `wallet-service` publishes `TOPUP` and `TRANSFER` events to RabbitMQ (`wallet_events`), which are asynchronously consumed and manually acknowledged by `notification-service`.
- **Production-Ready Containerization:** Multi-stage Docker builds (`golang:1.26-alpine` → `alpine:3.20`) produce minimal images, orchestrated via Docker Compose with healthchecks and `.env`-based configuration.

---

## Tech Stack

### Backend
- **Language:** Go 1.26
- **HTTP Framework:** Gin (`github.com/gin-gonic/gin`)
- **Database:** PostgreSQL 16 (`github.com/lib/pq`)
- **Message Broker:** RabbitMQ 3 (`github.com/rabbitmq/amqp091-go`)
- **Authentication:** JWT (`github.com/golang-jwt/jwt/v5`)

### Frontend
- **Framework:** Next.js (App Router)
- **Language:** TypeScript
- **Styling:** Tailwind CSS

### Infrastructure
- **Environment Management:** `.env` (backend) & `frontend/.env.local` (frontend)
- **Containerization:** Docker & Docker Compose

---

## Project Structure

```text
payflow/
├── docker-compose.yml
├── .env.example
├── .gitignore
├── README.md
├── frontend/
│   ├── app/
│   │   ├── login/
│   │   │   └── page.tsx      # Login page
│   │   ├── register/
│   │   │   └── page.tsx      # Registration page
│   │   ├── globals.css       # Tailwind CSS styles
│   │   ├── layout.tsx        # Root layout
│   │   └── page.tsx          # Main Wallet Dashboard
│   ├── lib/
│   │   └── api.ts            # Fetch wrapper for auth-service & wallet-service
│   ├── .dockerignore
│   ├── .env.local            # Local API URLs (not committed)
│   └── Dockerfile
└── services/
    ├── auth-service/
    │   ├── cmd/main.go
    │   ├── internal/
    │   │   ├── config/       # Environment configuration
    │   │   ├── database/     # PostgreSQL connection & schema init
    │   │   ├── handler/      # HTTP handlers (Register, Login, Me)
    │   │   ├── middleware/   # CORS middleware
    │   │   ├── model/        # User & request structs
    │   │   └── repository/   # User database queries
    │   ├── Dockerfile
    │   ├── .dockerignore
    │   ├── go.mod
    │   └── go.sum
    ├── wallet-service/
    │   ├── cmd/main.go
    │   ├── internal/
    │   │   ├── broker/       # RabbitMQ connection & event publisher
    │   │   ├── config/       # Environment configuration
    │   │   ├── database/     # PostgreSQL connection, schema & indexes
    │   │   ├── handler/      # HTTP handlers (Wallet, TopUp, Transfer, Transactions)
    │   │   ├── middleware/   # JWT Auth & CORS middleware
    │   │   ├── model/        # Wallet, Transaction & Event structs
    │   │   └── repository/   # Atomic SQL transactions & indexed pagination
    │   ├── Dockerfile
    │   ├── .dockerignore
    │   ├── go.mod
    │   └── go.sum
    └── notification-service/
        ├── cmd/main.go
        ├── internal/
        │   ├── config/       # Environment configuration
        │   ├── consumer/     # RabbitMQ consumer with manual ack
        │   └── model/        # TransactionEvent struct
        ├── Dockerfile
        ├── .dockerignore
        ├── go.mod
        └── go.sum
```

---

## Getting Started (Docker Compose)

### 1. Clone the Repository
```bash
git clone https://github.com/oginnn/payflow.git
cd payflow
```

### 2. Configure Environment Variables
Copy `.env.example` to `.env` for the backend and update values as needed (especially `JWT_SECRET`):
```bash
cp .env.example .env
```

Create `frontend/.env.local` for the Next.js dashboard (ignored by Git):
```env
NEXT_PUBLIC_AUTH_API_URL=http://localhost:8081
NEXT_PUBLIC_WALLET_API_URL=http://localhost:8082
```

### 3. Build and Run All Services
```bash
docker compose up --build -d
```

### 4. Verify Running Containers
```bash
docker compose ps
```

To inspect real-time logs (including incoming RabbitMQ notifications):
```bash
docker compose logs -f auth-service wallet-service notification-service
```

### Useful Local URLs
- **Frontend Dashboard:** `http://localhost:3000`
- **Auth Service Health:** `http://localhost:8081/health`
- **Wallet Service Health:** `http://localhost:8082/health`
- **RabbitMQ Management UI:** `http://localhost:15672` *(default: `guest` / `guest`, or values set in `.env`)*
- **Auth DB (PostgreSQL):** `localhost:5433` (`auth_db`)
- **Wallet DB (PostgreSQL):** `localhost:5434` (`wallet_db`)

---

## Frontend Features (Next.js Web Dashboard)

- **Authentication:** User registration and login integrated with `auth-service` (`:8081`) using JWT stored in `localStorage`.
- **Wallet Dashboard:** Real-time balance display, user/wallet ID overview, and protected route redirection.
- **Instant Top-Up & Transfer:** Forms for adding balance and transferring funds to other PayFlow users by `user_id` via `wallet-service` (`:8082`).
- **Transaction History:** Filterable table (`All`, `TOPUP`, `TRANSFER`) with server-side pagination.

---

## API Endpoints

### Auth Service (`http://localhost:8081`)

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `GET` | `/health` | No | Service health check |
| `POST` | `/register` | No | Register a new user account |
| `POST` | `/login` | No | Authenticate user and receive a JWT token |
| `GET` | `/me` | Bearer JWT | Get authenticated user profile |

### Wallet Service (`http://localhost:8082`)

All `/wallet` endpoints require the `Authorization: Bearer <JWT_TOKEN>` header.

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `GET` | `/health` | No | Service health check |
| `GET` | `/wallet` | Bearer JWT | Get or automatically initialize the authenticated user's wallet |
| `POST` | `/wallet/topup` | Bearer JWT | Top up wallet balance and emit a `TOPUP` event |
| `POST` | `/wallet/transfer` | Bearer JWT | Transfer balance atomically to another user and emit a `TRANSFER` event |
| `GET` | `/wallet/transactions` | Bearer JWT | Get paginated transaction history (`?page=1&limit=10&type=TOPUP\|TRANSFER`) |

#### Sample Transaction History Response
```json
{
  "page": 1,
  "limit": 10,
  "total_data": 5,
  "total_pages": 1,
  "has_next": false,
  "has_prev": false,
  "filter_type": "",
  "transactions": [
    {
      "id": 2,
      "type": "TRANSFER",
      "from_user_id": 1,
      "to_user_id": 2,
      "amount": 25000,
      "created_at": "2026-12-22T14:30:00Z"
    },
    {
      "id": 1,
      "type": "TOPUP",
      "to_user_id": 1,
      "amount": 100000,
      "created_at": "2026-12-22T14:25:00Z"
    }
  ]
}
```

---

## Future Improvements

- Unit and integration tests for wallet concurrency and transaction flows
- API Gateway / reverse proxy (e.g., Nginx or Traefik)
- CI/CD pipeline with GitHub Actions
- Rate limiting and structured logging

---

## License

This project is open-source and available for educational and portfolio purposes.