# Go REST API Project

A standard REST API service built with Go, Gin framework, and SQLite.

## Features

- **RESTful API**: Built using [Gin](https://github.com/gin-gonic/gin).
- **Database**: SQLite with `database/sql`.
- **Authentication**: JWT-based authentication.
- **Documentation**: Swagger/OpenAPI auto-generated docs.
- **Hot Reload**: configured with [Air](https://github.com/air-verse/air).

## Prerequisites

- **Go**: Version 1.22+ recommended.
- **Air**: (Optional) For hot reloading during development.
  ```bash
  go install github.com/air-verse/air@latest
  ```

## Setup & Installation

1.  **Clone the repository:**
    ```bash
    git clone <repository_url>
    cd <repository_name>
    ```

2.  **Install dependencies:**
    ```bash
    go mod tidy
    ```

3.  **Environment Configuration:**
    Create a `.env` file in the root directory (optional, defaults provided):
    ```env
    PORT=8080
    JWT_SECRET=your_secure_secret_key
    ```

## Database Migrations

The project uses a custom migration tool located in `cmd/migrate`.

1.  **Run Migrations (Up):**
    ```bash
    go run cmd/migrate/main.go up
    ```

2.  **Rollback Migrations (Down):**
    ```bash
    go run cmd/migrate/main.go down
    ```

## Running the Application

### Development Mode (with Air)
If you have `air` installed, simply run:
```bash
air
```
This will start the server at `http://localhost:8080` (or your configured port) and auto-reload on code changes.

### Standard Execution
To run without hot-reload:
```bash
go run cmd/api
```
*Note: Ensure you run this from the project root so it can find the `data.db` file.*

## API Documentation

Swagger documentation is available when the server is running.

- **Swagger UI**: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

### Updating Documentation
If you modify API annotations, regenerate the Swagger files:
```bash
swag init -g cmd/api/main.go
```
*(Requires `swag` tool: `go install github.com/swaggo/swag/cmd/swag@latest`)*

## Project Structure

- `cmd/api`: Main API entry point and handlers.
- `cmd/migrate`: Database migration tool source.
- `internal/database`: Database models and logic.
- `internal/env`: Environment variable helpers.
- `docs`: Generated Swagger documentation.
