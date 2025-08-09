# Tempo - Event-Driven Time Tracking API

## Overview

Tempo is a technology exploration project building a time tracking service.

## Tech Stack

*   **Language:** Go (>=1.24)
*   **Database:** PostgreSQL
*   **ORM/DB Helper:** `sqlx`
*   **Message Queue:** RabbitMQ
*   **Authentication:** JWT-based
*   **Database Migrations:** Flyway
*   **API Documentation:** OpenAPI v3 (generated with Redocly CLI)

## Prerequisites

Before you begin, ensure you have the following installed:

*   [Docker](https://docs.docker.com/get-docker/)
*   [Docker Compose](https://docs.docker.com/compose/install/)
*   [Go](https://golang.org/doc/install) (>=1.24) - for local development and `go generate`
*   [Node.js and npm](https://nodejs.org/en/download/) - for generating API documentation

## Getting Started

Follow these steps to get the Tempo API up and running on your local machine.

1.  **Clone the repository:**

    ```bash
    git clone https://github.com/thescarletmanuka/tempo.git
    cd tempo
    ```

2.  **Generate Go API Code:**

    The API handlers and models are generated from the OpenAPI specification. Run the following command to generate them:

    ```bash
    go generate ./...
    ```

3.  **Build and Run with Docker Compose:**

    This command will build the Go application, start the PostgreSQL database, RabbitMQ, and run database migrations using Flyway.

    ```bash
    docker-compose up --build
    ```

    The services will be accessible at:
    *   **API:** `http://localhost:8080`
    *   **PostgreSQL:** `localhost:5432`
    *   **RabbitMQ Management UI:** `http://localhost:15672` (default user/pass: guest/guest)

## API Endpoints

The API adheres to the OpenAPI v3 specification. Key endpoints include:

*   `POST /auth/register`: Register a new user.
*   `POST /auth/login`: Log in a user and receive a JWT.
*   `GET /projects`: Get all projects for the authenticated user.
*   `POST /projects`: Create a new project for the authenticated user.
*   `GET /projects/{projectId}/entries`: Get time entries for a specific project.
*   `POST /projects/{projectId}/entries`: Create a new time entry for a project.

## API Documentation

Static HTML documentation for the API is generated from the `api/openapi.yaml` file. To generate or update it:

1.  **Install Redocly CLI (if not already installed):**

    ```bash
    npm install -g @redocly/cli
    ```

2.  **Generate Documentation:**

    ```bash
    npx @redocly/cli build-docs api/openapi.yaml -o docs/index.html
    ```

    You can then open `docs/index.html` in your web browser.

## Database Migrations

Database migrations are handled by Flyway. The migration scripts are located in the `sql/` directory. When you run `docker-compose up`, Flyway automatically applies any pending migrations to the PostgreSQL database.

