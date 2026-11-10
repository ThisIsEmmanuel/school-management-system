# School Management System — Backend

The backend is a REST API for the Brightfield Academy School Management System. It handles authentication, student records, classes, subjects, attendance, grades, timetables and announcements.

Built with Go, Gin and PostgreSQL using pgx.

## Technology Stack

- Go
- Gin
- PostgreSQL
- pgx
- JWT

## Project Structure

```text
backend-go/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── config/
│   ├── db/
│   ├── handler/
│   ├── middleware/
│   ├── models/
│   ├── repository/
│   ├── routes/
│   ├── service/
│   ├── utils/
│   └── worker/
├── migrations/
├── .env.example
├── go.mod
└── README.md
```

### Package Responsibilities

- `cmd/server`: Application entry point.
- `config`: Environment configuration.
- `db`: Database connection and initialization.
- `handler`: HTTP request handling.
- `middleware`: Authentication, authorization and CORS.
- `models`: Application data structures.
- `repository`: Database queries.
- `routes`: API route registration.
- `service`: Application logic.
- `utils`: Shared helper functions.
- `worker`: Background tasks.

## Getting Started

### Requirements

- Go version specified in `go.mod`.
- Access to a PostgreSQL database.

### 1. Configure environment variables

Copy the example file:

```powershell
Copy-Item .env.example .env
```

Configure the required values in `.env`:

| Variable | Description |
|---|---|
| `PORT` | API server port |
| `API_BASE` | API route prefix |
| `DATABASE_URL` | PostgreSQL connection string |
| `JWT_SECRET` | JWT signing secret |
| `ALLOWED_ORIGINS` | Allowed frontend origins |
| `RUN_MIGRATION` | Controls database migration |
| `RUN_SEED` | Controls initial administrator setup |
| `MIGRATIONS_PATH` | Database schema file location |
| `ADMIN_NAME` | Initial administrator name |
| `ADMIN_EMAIL` | Initial administrator email |
| `ADMIN_PASSWORD` | Initial administrator password |

### 2. Start the backend

Download dependencies:

```bash
go mod download
```

Run the application:

```bash
go run ./cmd/server
```

The API runs on port `5000` by default.

### 3. Database initialization

For an initial setup, configure `RUN_MIGRATION` and `RUN_SEED` as needed in `.env`. Configure the administrator details if initial administrator creation is required.

After initialization, disable these options unless another migration or seed operation is intended.

## API Endpoints

All API endpoints use the `/api` prefix by default. Protected endpoints require a valid JWT.

| Method | Endpoint | Access |
|---|---|---|
| POST | `/auth/login` | Public |
| POST | `/auth/register` | Admin |
| POST | `/auth/change-password` | Authenticated |
| GET | `/students` | Admin, teacher |
| GET | `/students/me` | Student |
| GET | `/students/:id` | Authenticated |
| POST, PUT, DELETE | `/students` and `/students/:id` | Admin |
| GET | `/classes` | Authenticated |
| GET | `/classes/:id/subjects` | Authenticated |
| POST, DELETE | `/classes` and `/classes/:id` | Admin |
| POST | `/classes/:id/subjects` | Admin, teacher |
| POST | `/attendance` | Admin, teacher |
| GET | `/attendance/class/:classId` | Admin, teacher |
| GET | `/attendance/student/:studentId` | Authenticated |
| POST | `/grades` | Admin, teacher |
| GET | `/grades/student/:studentId` | Authenticated |
| GET | `/timetable/class/:classId` | Authenticated |
| POST | `/timetable` | Admin, teacher |
| GET | `/announcements` | Authenticated |
| POST | `/announcements` | Admin |
| GET | `/stats` | Admin, teacher |

Access to individual student records is subject to role and ownership restrictions.

## Health Check

The backend provides a health endpoint:

```text
GET /health
```

It reports the application and database health.

## Running Tests

From the `backend-go` directory:

```bash
go test -count=1 ./...
```

## Deployment

The backend runs on an Ubuntu AWS EC2 instance as a systemd service named `school-api`.

To build the application:

```bash
go build -o school-api ./cmd/server
```

To restart the deployed service:

```bash
sudo systemctl restart school-api
```

To view application logs:

```bash
sudo journalctl -u school-api -n 30 --no-pager
```