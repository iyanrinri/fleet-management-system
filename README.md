# Fleet Management System

A backend system for real-time fleet management using Go (Fiber), RabbitMQ, MQTT, and PostgreSQL.

## Tech Stack

- **Language**: Go 1.22+
- **Framework**: Fiber
- **Database**: PostgreSQL
- **Message Broker**: RabbitMQ (AMQP) & Mosquitto (MQTT)

## Project Structure

This project follows **Clean Architecture** principles, inspired by [Golang Clean Architecture](https://github.com/khannedy/golang-clean-architecture)

### Prerequisites

- Docker & Docker Compose
- Go 1.22+

### Installation & Run

1.  **Clone the repository**
2.  **Setup Environment**
    Copy `.env.example` to `.env`:

    ```bash
    cp .env.example .env
    ```

    Adjust configurations in `.env`

3.  **Run with Docker Compose**
    ```bash
    docker compose up -d --build
    ```
    This will start:
    - `fleet_backend`: The Go API server.
    - `fleet_postgres`: Database.
    - `fleet_rabbitmq`: Message Queue (AMQP).
    - `fleet_mosquitto`: MQTT Broker.

### API Endpoints

- **Get All Vehicles**: `GET /vehicles`
- **Get Last Location**: `GET /vehicles/:vehicle_id/location`
- **Get Location History**: `GET /vehicles/:vehicle_id/history?start=<timestamp>&end=<timestamp>`

Import `postman_collection.json` to Postman for ready-to-use requests.

## Mock Data Publisher

You can simulate vehicle movement using the provided mock script.

```bash
go run cmd/mock/main.go [flags]
```

**Flags:**

- `--id`: Vehicle ID (default: "B1234XYZ")
- `--name`: Vehicle Name (default: "Toyota Avanza")
- `--type`: Vehicle Type (default: "Car")
- `--plate`: License Plate (default: "B 1234 XYZ")

**Example:**

```bash
go run cmd/mock/main.go --id="D5678DEF" --name="Daihatsu Gran Max" --type="Van" --plate="D 5678 DEF"
```

## Monitoring

- **RabbitMQ Management UI**: [http://localhost:15672](http://localhost:15672) (User: `guest`, Pass: `guest`)
- **API Server**: [http://localhost:8080](http://localhost:8080)
- **MQTT Monitor**: open file `mqtt-dashboard.html` in browser
