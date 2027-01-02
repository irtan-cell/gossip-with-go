# Gossip with Go

Gossip with Go is a small discussion forum inspired by Reddit. The aim is to
let visitors browse topics, posts, and comments, while registered users can
create content and manage what they own.

This is a personal project I am building while learning how to connect a React
frontend, a Go backend, and a MySQL database.

## Current status

The project is still in progress. So far, it includes:

- A Vite, React, and TypeScript frontend with React Router and Material UI.
- A Go API using Gin.
- MySQL configuration and the first database migration for `users`.
- Username and password registration with validation and bcrypt password hashing.
- JWT authentication stored in an HttpOnly cookie, together with logout and current-user checks.
- Registration handler and service tests.
- GitHub Actions checks for the frontend and backend.

The next parts are topics, posts, and comments.

## Planned MVP

For the first version, I plan to support:

- Registering, logging in, and logging out.
- Browsing topics, posts, and comments.
- Creating and managing topics, posts, and comments.
- Ownership checks for edits and deletions.
- Basic loading, empty, validation, and error states.

Voting, search, media uploads, and comment replies are outside the initial MVP.

## Tech stack

### Frontend

- React
- TypeScript
- Vite
- React Router
- Material UI

### Backend

- Go
- Gin
- MySQL
- `database/sql` with the MySQL driver
- bcrypt for password hashing
- JWTs for authentication, stored in an HttpOnly cookie

## Project structure

```text
frontend/   React frontend
backend/    Go API and database code
docs/       Project planning documents
```

The more detailed plan is in [`docs/planning.md`](docs/planning.md).

## Running locally

You will need Node.js, Go, and a local MySQL installation.

### Backend

1. Create a MySQL database and application user.
2. Apply the migrations in `backend/db/migrations`.
3. Copy the environment example and update the database values:

   ```bash
   cd backend
   cp .env.example .env
   ```

4. Start the API:

   ```bash
   go run ./cmd/api
   ```

The backend runs on `http://localhost:8080`.

### Frontend

In a second terminal:

```bash
cd frontend
npm install
npm run dev
```

The frontend runs on the local URL shown by Vite, usually
`http://localhost:5173`.

## Development checks

```bash
# Backend tests
cd backend
go test ./...

# Frontend checks
cd ../frontend
npm run lint
npm run format
npm run build
```

## Repository

[GitHub repository](https://github.com/irtan-cell/gossip-with-go)
