# Titan Ledger

Titan Ledger is a robust ledger service built with Go, implementing a Hexagonal Architecture (Ports and Adapters) to ensure separation of concerns and maintainability. It provides gRPC APIs for managing accounts, deposits, withdraws, and balance inquiries, backed by a PostgreSQL database.

## Architecture

The project follows the **Hexagonal Architecture** pattern:
-   **Core (Domain)**: Contains the business logic and domain models (`internal/core`).
-   **Ports**: Interfaces that define how the core interacts with the outside world (`internal/core/ports`).
-   **Adapters**: Implementations of the ports.
    -   **Primary (Driving) Adapters**: gRPC Server (`internal/adapters/grpc`).
    -   **Secondary (Driven) Adapters**: PostgreSQL Repository (`internal/adapters/repository`).

## Tech Stack

-   **Language**: Go 1.25+
-   **Communication**: gRPC / Protobuf
-   **Database**: PostgreSQL
-   **Containerization**: Docker & Docker Compose

## Prerequisites

-   [Go 1.25+](https://go.dev/dl/)
-   [Docker](https://www.docker.com/) & Docker Compose

## Getting Started

### 1. Start the Database

Use Docker Compose to start the PostgreSQL database.

```bash
docker-compose up -d
```

This will start a Postgres 15 container exposing port `5432` with the database `ledger_db`.

### 2. Run the Server

Run the application using the Go CLI.

```bash
go run cmd/server/main.go
```

The server will start on port `9090`.

## API Definition

The API is defined in [`proto/ledger.proto`](proto/ledger.proto).

### Available RPCs

-   `CreateAccount`: Creates a new account with an owner.
-   `Deposit`: Adds funds to an account.
-   `Withdraw`: Removes funds from an account.
-   `GetAccount`: Retrieves account details including balance.

## Testing with gRPCurl

The server has **reflection enabled**, so you can use [grpcurl](https://github.com/fullstorydev/grpcurl) to inspect and test the API.

**List Services:**
```bash
grpcurl -plaintext localhost:9090 list
```

**Create an Account:**
```bash
grpcurl -plaintext -d '{"id": "1", "owner_name": "Antonio"}' localhost:9090 ledger.LedgerService/CreateAccount
```

**Deposit Funds:**
```bash
grpcurl -plaintext -d '{"id": "1", "amount": 100}' localhost:9090 ledger.LedgerService/Deposit
```

**Get Account Balance:**
```bash
grpcurl -plaintext -d '{"id": "1"}' localhost:9090 ledger.LedgerService/GetAccount
```
