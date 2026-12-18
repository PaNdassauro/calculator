# Calculator

A full-stack calculator built with a **React + TypeScript** frontend and a **Go** backend.

## Supported Operations

- Addition (`+`)
- Subtraction (`−`)
- Multiplication (`×`)
- Division (`÷`)
- Exponentiation (`xʸ`)
- Square Root (`√`)
- Percentage (`%`)

## Project Structure

- `backend/` — Go HTTP server (`cmd/server`) and core math/API packages (`internal/calculator`, `internal/httpapi`)
- `frontend/` — React + TypeScript + Vite application (`src/`)

## Running Locally

### 1. Start the Go Backend

```bash
cd backend
go run ./cmd/server
```

The server listens on `:8080` by default (configurable via `HOST`, `PORT`, and `CORS_ALLOWED_ORIGIN` environment variables).

### 2. Start the React Frontend

```bash
cd frontend
npm install
npm run dev
```

Vite serves the frontend and proxies `/api` requests to `http://localhost:8080` (or set `VITE_API_URL` to point to a custom backend URL).

## Running Tests

### Backend Tests

```bash
cd backend
go test -v -race ./...
go vet ./...
```

### Frontend Tests & Build

```bash
cd frontend
npm test
npm run build
```

## API Endpoints

See [API_DOCS.md](API_DOCS.md) for full `cURL` examples and error codes.

- `GET /api/health` (`Allow: GET`) → `200 OK` `{ "status": "ok" }`
- `POST /api/calculate` (`Allow: POST`)
  - Request: `{ "operation": "add" | "subtract" | "multiply" | "divide" | "exponent" | "sqrt" | "percent", "a": number, "b"?: number }`
  - Success (`200 OK`): `{ "operation": string, "a": number, "b"?: number, "result": number }`
  - Validation / Payload Error (`400`, `405`, `413`): `{ "code": string, "error": string }`
  - Math Edge-Case Error (`422`): `{ "code": string, "error": string }` (e.g. `DIVISION_BY_ZERO`, `NEGATIVE_SQRT`, `ZERO_NEGATIVE_EXPONENT`, `NON_REAL_RESULT`, `NUMERIC_OVERFLOW`)
