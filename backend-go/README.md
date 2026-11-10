# School Management System: Backend (Go)

REST API for the School Management System. It handles login, students, classes, subjects, timetable, attendance, grades and announcements for three roles: admin, teacher and student.

Built with Go, Gin, PostgreSQL (pgx) and JWT. The backend runs as a standalone Go application and connects to a cloud-hosted PostgreSQL database.

## Project structure

```text
backend-go/
├── cmd/
│   └── server/
│       └── main.go            the only entry point: wires everything together and starts the server
├── internal/
│   ├── config/                reads settings from environment variables
│   ├── db/                    database connection, migration and seed
│   ├── models/                the data shapes (User, Student, Class, ...)
│   ├── repository/            ALL SQL lives here, one file per table
│   ├── service/               business rules and permission checks
│   ├── handler/               HTTP only: read the request, call a service, write the response
│   ├── middleware/             login check, role check, CORS
│   ├── routes/                which URL goes to which handler
│   ├── worker/                background goroutine that watches the database
│   └── utils/                  responses, errors, JWT, passwords
├── migrations/
│   └── schema.sql             the database tables
├── .env.example
└── go.mod
```

There is no `storage` package yet because the system does not store files. If photo uploads are added, they would go in `internal/storage` (for example, student photos in Amazon S3).

## How a request flows

```text
Browser ─▶ routes ─▶ middleware (login + role) ─▶ handler ─▶ service ─▶ repository ─▶ PostgreSQL
```

- **handler**: reads the JSON, calls the service, sends the response. No SQL and no business rules.
- **service**: checks the rules (score 0 to 100, valid dates, a student can only see their own data).
- **repository**: runs the SQL. Nothing else touches the database.

Because the rules sit in the service layer, they can be tested without a database (see `internal/service/validation_test.go`).

## Run it on your computer

1. Install the Go version required by `go.mod`.
2. Make sure you have access to your cloud PostgreSQL database and obtain its connection string from your database provider.
3. Copy `.env.example` to `.env`.
4. Open `.env` and configure:
   - `DATABASE_URL` with your cloud PostgreSQL connection string. Use `sslmode=require` if required by your database provider.
   - `JWT_SECRET` with a long, random secret string.
   - `ALLOWED_ORIGINS` with the frontend website address.
5. For the first run, set `RUN_MIGRATION=true`. If the first administrator has not been created yet, also set `RUN_SEED=true`.
6. From the `backend-go` folder, run:

```bash
go mod tidy
go run ./cmd/server
```

After the initial migration and administrator setup, set `RUN_MIGRATION=false` and `RUN_SEED=false` in `.env`.

Open [http://localhost:5000/health](http://localhost:5000/health). You should see `"status": "ok"`.

The first administrator comes from `ADMIN_NAME`, `ADMIN_EMAIL` and `ADMIN_PASSWORD`. Change the password after the first login.

## Settings (environment variables)

| Name | Meaning | Default |
|---|---|---|
| `PORT` | Port the API listens on | `5000` |
| `API_BASE` | Start of every API path | `/api` |
| `DATABASE_URL` | PostgreSQL connection string | required |
| `JWT_SECRET` | Secret that signs login tokens | required |
| `ALLOWED_ORIGINS` | Websites allowed to call the API, comma separated | empty |
| `RUN_MIGRATION` | `true` creates the tables on start | `false` |
| `RUN_SEED` | `true` creates the first admin on start | `false` |
| `MIGRATIONS_PATH` | Where the schema file is | `migrations/schema.sql` |
| `ADMIN_NAME`, `ADMIN_EMAIL`, `ADMIN_PASSWORD` | First administrator | none |

## API

Every response has the same shape: `{ "data": ..., "error": null }` on success and `{ "data": null, "error": "message" }` on failure.

All paths start with `API_BASE` (`/api`). Except login and health, every request needs the header `Authorization: Bearer <token>`.

| Method | Path | Who |
|---|---|---|
| GET | `/health` | anyone |
| POST | `/auth/login` | anyone |
| POST | `/auth/register` | admin |
| POST | `/auth/change-password` | any logged-in user |
| GET | `/students` | admin, teacher |
| GET | `/students/me` | student |
| GET | `/students/:id` | logged in (students see only their own) |
| POST, PUT, DELETE | `/students`, `/students/:id` | admin |
| GET | `/classes`, `/classes/:id/subjects` | logged in |
| POST, DELETE | `/classes`, `/classes/:id` | admin |
| POST | `/classes/:id/subjects` | admin, teacher |
| POST | `/attendance` | admin, teacher |
| GET | `/attendance/class/:classId?date=YYYY-MM-DD` | admin, teacher |
| GET | `/attendance/student/:studentId` | logged in (students see only their own) |
| POST | `/grades` | admin, teacher |
| GET | `/grades/student/:studentId` | logged in (students see only their own) |
| GET | `/timetable/class/:classId` | logged in |
| POST | `/timetable` | admin, teacher |
| GET | `/announcements` | logged in |
| POST | `/announcements` | admin |
| GET | `/stats` | admin, teacher |

## Concurrency and error handling

- **Dashboard totals** (`internal/service/stats_service.go`): four counts run in four goroutines at the same time. The error channel has room for all four errors and each goroutine calls `wg.Done()` with `defer`, so nothing can block forever.
- **Database monitor** (`internal/worker/db_monitor.go`): a background goroutine pings the database every 30 seconds. If the database goes down, the server keeps running, logs the change, and `/health` answers `503 degraded` until it is back.
- **Graceful shutdown**: on Ctrl+C or when the server process is stopped, the server finishes the requests in progress, stops the worker, then closes the database.
- **Errors are returned, not fatal.** No code calls `log.Fatal`. Functions return errors, and the layer above decides what to do. Handlers log unexpected errors and send a general message to the user. A failed migration or seed is logged and the server keeps running. Only a missing setting (`DATABASE_URL`, `JWT_SECRET`) stops the program, because it cannot work without them. It logs the reason and exits from `main`.

## Update the AWS server

```bash
cd ~/school-management-system
git pull
cd backend-go
go build -o school-api ./cmd/server
sudo systemctl restart school-api
sudo journalctl -u school-api -n 30 --no-pager
```

The existing `school-api.service` file does not change. Keep the same `.env`, and configure this allowed origin so your frontend can call the API:

```text
ALLOWED_ORIGINS=http://brightfield-academy-frontend.s3-website-us-east-1.amazonaws.com
```

## Tests

```bash
go test ./...
