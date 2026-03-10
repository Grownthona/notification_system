# Catena Notification System

A production-ready notification system built with Go, supporting multiple notification channels (Email, SMS) with features like asynchronous processing via RabbitMQ, retry mechanisms, and a modular architecture.

## Architecture Overview

The project follows a modular structure inspired by Hexagonal Architecture principles:

- `cmd/`: Entry points for the API server and worker process.
- `configs/`: Centralized configuration management and environment variables.
- `internal/`:
    - `api/`: HTTP handlers and middleware.
    - `app/`: Application logic and use cases.
    - `domain/`: Business entities and interfaces.
    - `infrastructure/`: External implementations (Persistence, Message Queues, Providers).
        - `persistence/mysql/`: MySQL database implementation.
        - `queue/rabbitmq/`: RabbitMQ implementation for queueing.
        - `provider/`: Third-party notification services (Email, SMS).
- `scripts/migrations/`: Database schema migrations.

## Getting Started

### Prerequisites

- Go 1.25.6+
- MySQL
- RabbitMQ

### Installation

1. Clone the repository.
2. Install dependencies:
   ```bash
   make deps
   ```
3. Set up your environment variables in `configs/.env`. Use `configs/.env.template` as a guide.

### Database Migrations

Run migrations to set up your database schema:
```bash
make migrate-up
```

## Usage

### Running the System

You can run the API server and the worker process using the provided `Makefile`:

- **Start API Server:**
  ```bash
  make run-server
  ```
- **Start Worker Process:**
  ```bash
  make run-worker
  ```

### API Endpoints

- `POST /api/notifications`: Create a new notification request.
    - **Body:**
      ```json
      {
        "type": "email",
        "recipient": "user@example.com",
        "subject": "Hello",
        "message": "This is a test notification."
      }
      ```

## Development

- **Build:** `make build`
- **Test:** `make test`
- **Lint:** `make lint`
- **Format:** `make fmt`
- **Clean:** `make clean`

## License

MIT
