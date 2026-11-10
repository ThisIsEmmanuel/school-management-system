# Brightfield Academy — School Management System

A web-based School Management System developed as part of the Student Industrial Work Experience Scheme (SIWES). It provides separate access for administrators, teachers and students to manage and view school-related information.

## Features

- User authentication and role-based access.
- Student and class management.
- Subject management.
- Attendance recording and tracking.
- Grade management.
- Class timetables.
- School announcements.
- Role-based dashboards.

## Technology Stack

| Component | Technology |
|---|---|
| Frontend | React, Vite |
| Backend | Go, Gin |
| Database | PostgreSQL |
| Database driver | pgx |
| Authentication | JWT |
| Frontend hosting | Amazon S3 |
| Backend hosting | AWS EC2 |

## Project Structure

```text
school-management-system/
├── backend-go/
│   ├── cmd/
│   ├── internal/
│   ├── migrations/
│   ├── go.mod
│   └── README.md
│
├── frontend/
│   ├── public/
│   ├── src/
│   ├── package.json
│   └── vite.config.js
│
└── README.md
```

## Getting Started

### Requirements

- Go
- Node.js and npm
- PostgreSQL
- Git

### Backend

```powershell
cd backend-go
Copy-Item .env.example .env
```

Configure the required environment variables in `.env`, including the database connection string and JWT secret.

Then run:

```bash
go mod download
go run ./cmd/server
```

The backend runs on port `5000` by default.

See [Backend Documentation](backend-go/README.md) for more information.

### Frontend

Open another terminal:

```powershell
cd frontend
```

Configure the frontend `.env` file:

```env
VITE_API_URL=http://localhost:5000/api
```

Install dependencies and start the development server:

```bash
npm install
npm run dev
```

## Deployment

The application is deployed using AWS services:

- **Frontend:** Amazon S3 static website hosting.
- **Backend:** Ubuntu server hosted on Amazon EC2.
- **Database:** PostgreSQL hosted separately.

## Project Purpose

The project demonstrates the development of a web-based school management application using modern frontend, backend and database technologies.