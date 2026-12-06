# School Management Backend

## Run

1. If `.env` is missing, copy `.env.example` to `.env`. If `.env` already exists, do not overwrite it; add the required variables.
2. Set a JWT secret of at least 32 bytes in `JWT_SECRET`. On the first run, set `INITIAL_ADMIN_EMAIL` and `INITIAL_ADMIN_PASSWORD` (at least 12 characters).
3. Run `go run .` from this folder, then open `http://localhost:8081`.

## Overview

The first run creates an admin account from environment variables. An existing database is not overwritten with a new admin account.

The frontend includes setup, student, teacher, attendance, marks, fees, and routine workflows.

## Security

- The server does not start if the JWT secret is too short.
- The frontend is served from the same origin. Set `CORS_ALLOWED_ORIGINS` for other origins.
- Keep `.env`, the SQLite database, and the backup folder out of public repositories.

## Database backup

Run `go run . backup` from this folder. On Windows, `backup.ps1` is also available.

Backups are timestamped SQLite snapshots in `BACKUP_DIR` (default: `backups/`).

Before restoring, stop the server and replace the database file referenced by `DB_PATH`, then restart the server.

## API tests

Run:

```sh
go test ./...
```

## Fees

Admin or accountant tokens can use:

- `GET /api/fees` - filter by `student_id`, `period`, `status` (`unpaid`, `partial`, `paid`)
- `PUT /api/fees/:id` - update fee information or `paid_amount`

## Weekly routine

Routine JSON uses `class_id`, `subject_id`, `teacher_id`, `day`, `start_time`, and `end_time`. Days use Monday-Sunday, and times use `HH:MM`. Overlapping routines for the same class are rejected.
