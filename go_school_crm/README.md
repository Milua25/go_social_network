# Go School CRM

A RESTful CRUD API for managing school entities (students, teachers, executives) built with Go, MariaDB, and TLS/HTTP2.

## Prerequisites

- [Go 1.26+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/) and [Docker Compose](https://docs.docker.com/compose/)
- `make`

---

## Database Setup

### 1. Configure environment variables

Create a `.env` file in the project root (copy the values below and adjust as needed):

```env
DB_HOST=localhost
DB_PORT=3306
DB_USER=http_crud
DB_PASSWORD='password123$1'
DB_NAME=school
LOG_LEVEL=debug
```

> The `.env` file is loaded automatically by the `makefile` and by the app at startup via `godotenv`.

---

### 2. Start the database with Docker

The `docker-compose.yml` spins up a **MariaDB 10.5** instance and a **phpMyAdmin** UI.

```bash
make start-docker
```

This starts:
| Service     | URL / Address          | Credentials                          |
|-------------|------------------------|--------------------------------------|
| MariaDB     | `localhost:3306`       | user: `http_crud` / pw: `password123$1` |
| phpMyAdmin  | http://localhost:8080  | root password: `password123$1`       |

---

### 3. Grant privileges (first-time setup)

After the containers are running, connect to MariaDB as root and grant the application user full access:

```bash
docker exec -it mariadb-alpine-container mariadb -u root -p
```

When prompted, enter the root password: `password123$1`

Then run:

```sql
GRANT ALL PRIVILEGES ON *.* TO 'http_crud'@'%' IDENTIFIED BY 'password123$1' WITH GRANT OPTION;
FLUSH PRIVILEGES;
```

---

### 4. Create the application database

While still in the MariaDB shell (or via phpMyAdmin), create the database that matches `DB_NAME` in your `.env`:

```sql
CREATE DATABASE IF NOT EXISTS school CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

---

### 5. Run database migrations

The app uses [`golang-migrate`](https://github.com/golang-migrate/migrate) and automatically applies migrations on startup from the `migrations/` directory. Place your `.up.sql` / `.down.sql` files there before starting the server.

Migration files should follow the naming convention:

```
migrations/
  000001_create_students_table.up.sql
  000001_create_students_table.down.sql
  000002_create_teachers_table.up.sql
  ...
```

Migrations run automatically when you start the app (`make start` or `go run ./cmd/api`). If there are no new migrations, the app continues without error.

---

### 6. Seed the database

After migrations have run, populate the database with initial data using the seed binary (`cmd/seed`). It inserts **30 teachers** and **30 students** defined in `internal/seed/seed.go`.

```bash
make seedDatabase
```

Or run directly:

```bash
go run ./cmd/seed
```

The seeder is **idempotent** — re-running it skips any record whose email already exists and logs a message for each skip, so it is safe to run multiple times.

Expected output:

```text
INFO Successfully seeded 30 students
INFO Successfully seeded 30 teachers
```

---

## Running the Application

```bash
go run ./cmd/api
```

The server starts on `https://localhost:3000` (TLS/HTTP2). TLS certificates are read from `certs/cert.pem` and `certs/key.pem`.

---

## Useful Make Targets

| Target                | Description                                |
|-----------------------|--------------------------------------------|
| `make start-docker`   | Start MariaDB and phpMyAdmin containers    |
| `make stop-docker`    | Stop containers                            |
| `make restart-docker` | Restart containers                         |
| `make clear-docker`   | Remove all containers, volumes, networks   |
| `make seedDatabase`   | Seed the DB with 30 teachers + 30 students |
| `make test`           | Run all Go tests                           |
| `make clear-cache`    | Clear Go build, test, and module cache     |

---

## Stopping the Database

```bash
make stop-docker
```

To wipe all persisted data (volumes included):

```bash
make clear-docker
```
