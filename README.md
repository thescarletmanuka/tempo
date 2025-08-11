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
*   **API Documentation:** OpenAPI v3 ([docs](docs/index.html) generated with redocly)
*   **Event Documentation:** AsyncAPI v3 (no docs generated)

## Key Architectural Decisions

* Spec first - define API and Events then generate code
    * Generate API with `strict-server` to maximise generated validation and parsing. Not familiar enough to know exactly how validation I got.
    * Generated events are ugly as.
* Used jwt middleware rather than write my own, which caused choice to use Gin server to keep to one JWT library
    * good example of the questions a prototype could throw up
    * this conflicts mildly with using validation from the generated code which also wants a security layer (which could be setup as noop)
* Use sqlx to get as much struct marshalling as possible.  why write that yourself?
* Use Flyway for data migrations because I wanted to be able to repeatedly start (tests) from an empty database
    * Flyway was recommended as the simplest and was very easy to use
* Use outbox pattern for transactional efficiency
    * Tried to use a [library](https://github.com/oagudo/outbox?tab=readme-ov-file) but worked it the wrong way first time round and lost too much time.  
    * There seems to be no dominant library, probably reflecting the simplicity of the underlying pattern. I personally lean towards using standard/shared implementations where they are easily abstracted, and although I misread the docs this pattern seems well suited to a library.
* Integration tests - the magic here is mostly in the wiring, so hard to get meaningful unit tests
* Run tests against the built container - Good for CI tests, but slow for dev.  Need a tool to speed up the inner loop.


## Progress Status

I didn't get as far as I had hoped to.  Partly because I tried to use multiple tools for the first time (postgres, api generation, event generation) but also because I didn't focus enough on a minimal end-to-end path.  The latter was strongly related to trying out Gemini CLI - I fed it the overall requirements and never told it to work one bite at a time.  This was poor discipline, but a fascinating experience.

Giving Gemini its head worked until I got the outbox bits.  By then I had run out of Pro tokens, so the lesser model may have been a factor, but it is also the case that there didn't seem to be a widely used library and perhaps the LLM was less familiar with how to use the one I chose.  It had a lot of trouble with adding transactions, however, which I would have expected to be more common.  I have never done them myself using `sqlx`, so wasn't giving the little nudges I had been able to earlier. 

Anyhow, I basically got the API generated and database updates working but got bogged down adding transactions to the storage layer.  Ironically I had made a mistake and thought that I would call the outbox writer from within a transaction but instead the writer starts a transaction and calls my function.  So I wasted vast amounts of time doing the wrong thing, and eventually had to stop.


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

