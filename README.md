# 🧑‍💻 Go User API

A production-ready RESTful API built with Go + GoFiber to manage users with `name` and `dob` (date of birth). Age is calculated dynamically using Go's `time` package — never stored in the database.

---

## 🔧 Tech Stack

| Tool | Purpose |
|---|---|
| **GoFiber v2** | Fast HTTP web framework |
| **PostgreSQL** | Relational database |
| **SQLC** | Type-safe SQL → Go code generation |
| **Uber Zap** | Structured JSON logging |
| **go-playground/validator** | Request input validation |
| **UUID** | Unique request ID middleware |

---

## 🗂️ Project Structure

```
go-user-api/
├── cmd/
│   └── server/
│       └── main.go               # Entry point — wires all layers
├── config/
│   └── config.go                 # Loads env variables
├── db/
│   ├── migrations/
│   │   ├── 000001_create_users_table.up.sql    # Creates users table
│   │   └── 000001_create_users_table.down.sql  # Drops users table
│   └── sqlc/
│       ├── query.sql             # Raw SQL queries
│       ├── db.go                 # SQLC DB interface
│       ├── models.go             # SQLC generated User struct
│       └── queries.go            # SQLC generated query functions
├── internal/
│   ├── handler/
│   │   └── user_handler.go       # HTTP request/response layer
│   ├── repository/
│   │   └── user_repository.go    # Database access layer
│   ├── service/
│   │   ├── user_service.go       # Business logic + age calculation
│   │   └── user_service_test.go  # Unit tests for CalculateAge
│   ├── routes/
│   │   └── routes.go             # Route definitions
│   ├── middleware/
│   │   └── middleware.go         # RequestID + request logger
│   ├── models/
│   │   └── user.go               # Request/response structs with validation tags
│   └── logger/
│       └── logger.go             # Uber Zap initialisation
├── .env.example                  # Environment variable template
├── go.mod                        # Go module dependencies
├── sqlc.yaml                     # SQLC configuration
└── README.md
```

---

## 📊 Database Schema

```sql
CREATE TABLE IF NOT EXISTS users (
    id   SERIAL PRIMARY KEY,
    name TEXT   NOT NULL,
    dob  DATE   NOT NULL
);
```

> Age is **never stored** — it is always calculated dynamically from `dob` using Go's `time` package.

---


---

### Step 1 — Clone the repository
```bash
git clone https://github.com/Aadi-patel04/go-user-api.git
cd go-user-api
```

### Step 2 — Install dependencies
```bash
go mod tidy
```

### Step 3 — Configure environment
```bash
copy .env.example .env
```

Open `.env` and fill in your PostgreSQL credentials:
```env
APP_PORT=3000
DATABASE_URL=postgres://postgres:YOUR_PASSWORD@localhost:5432/userapi?sslmode=disable
```

### Step 4 — Create the database
```bash
psql -U postgres -c "CREATE DATABASE userapi;"
```

### Step 5 — Run the migration
```bash
psql -U postgres -d userapi -f db/migrations/000001_create_users_table.up.sql
```

### Step 6 — Start the server
```bash
go run cmd/server/main.go
```

You should see:
```
{"level":"info","msg":"Connected to PostgreSQL"}
{"level":"info","msg":"Server starting","port":"3000"}

 ┌───────────────────────────────────────────────────┐
 │                   Fiber v2.52.4                   │
 │               http://127.0.0.1:3000               │
 │       (bound on host 0.0.0.0 and port 3000)       │
 └───────────────────────────────────────────────────┘
```

---

## 🔄 API Endpoints

### POST /users — Create a user
```bash
curl -Method POST http://localhost:3000/users \
  -ContentType "application/json" \
  -Body '{"name": "Alice", "dob": "1990-05-10"}'
```
**Response — 201 Created:**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

---

### GET /users/:id — Get user with calculated age
```bash
curl http://localhost:3000/users/1
```
**Response — 200 OK:**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 36
}
```

---

### PUT /users/:id — Update a user
```bash
curl -Method PUT http://localhost:3000/users/1 \
  -ContentType "application/json" \
  -Body '{"name": "Alice Updated", "dob": "1991-03-15"}'
```
**Response — 200 OK:**
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

---

### DELETE /users/:id — Delete a user
```bash
curl -Method DELETE http://localhost:3000/users/1
```
**Response — 204 No Content**

---

### GET /users — List all users (paginated)
```bash
curl "http://localhost:3000/users?page=1&limit=10"
```
**Response — 200 OK:**
```json
[
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 36
  }
]
```

---

## ✅ Validation

Requests are validated using `go-playground/validator`. Invalid input returns `400 Bad Request`.

| Rule | Example bad input | Error |
|---|---|---|
| Name required | `""` | Field validation failed on 'required' tag |
| Date format | `"10-05-1990"` | Field validation failed on 'datetime' tag |

---

## 🔁 Middleware

Every request automatically gets:

| Middleware | What it does |
|---|---|
| **RequestID** | Injects a unique `X-Request-ID` UUID header in every response |
| **RequestLogger** | Logs method, path, status code, and duration via Uber Zap |

Example log output:
```json
{"level":"info","ts":1234567890,"msg":"Request completed","requestId":"42a8fca0-...","method":"POST","path":"/users","status":201,"duration":"3ms"}
```

---

## 🧪 Running Tests

Unit tests cover the `CalculateAge` function with 4 cases:

```bash
go test ./internal/service/... -v
```

Expected output:
```
=== RUN   TestCalculateAge_BirthdayPassed
--- PASS: TestCalculateAge_BirthdayPassed (0.00s)
=== RUN   TestCalculateAge_BirthdayNotYet
--- PASS: TestCalculateAge_BirthdayNotYet (0.00s)
=== RUN   TestCalculateAge_BirthdayToday
--- PASS: TestCalculateAge_BirthdayToday (0.00s)
=== RUN   TestCalculateAge_FixedDate
--- PASS: TestCalculateAge_FixedDate (0.00s)
PASS
ok      github.com/aditya/go-user-api/internal/service
```

---

## 🏗️ Architecture

The project follows a clean **layered architecture**:

```
HTTP Request
     ↓
  Middleware  (RequestID, Logger)
     ↓
   Handler    (parse & validate input, return response)
     ↓
   Service    (business logic, age calculation)
     ↓
 Repository   (SQL queries via SQLC)
     ↓
  PostgreSQL
```

Each layer has a single responsibility and communicates through interfaces — making it easy to test and maintain.

---

## 📝 Environment Variables

| Variable | Description | Default |
|---|---|---|
| `APP_PORT` | Port the server listens on | `3000` |
| `DATABASE_URL` | PostgreSQL connection string | — |

---

## 👤 Author

**Aditya Patel**
- GitHub: [@Aadi-patel04](https://github.com/Aadi-patel04)
- LinkedIn: [adityapatel004](https://linkedin.com/in/adityapatel004)