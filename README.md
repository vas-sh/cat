# 🐱 Cat Project

A Go project that works with PostgreSQL.

---

## 🚀 Setup

This project uses **Docker** for the database and a **Makefile** for common commands.

### 1. Create Database

Run PostgreSQL in Docker:

```bash
make create-db
```

This will start a container with:

* **Database:** `catdb`
* **User:** `catuser`
* **Password:** `5555`
* **Port:** `5435` (on host → `5432` inside container)

---

### 2. Run Application

Start the Go application:

```bash
make run
```

This runs:

```bash
go run cmd/main.go
```

---

## 🧪 Testing

We use **Swagger** for API documentation and testing.
