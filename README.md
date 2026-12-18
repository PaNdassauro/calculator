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
- `DESIGN.md` — Visual design system rules and token specification
- `API_DOCS.md` — REST API documentation and `cURL` examples
- `GEMINI.md` — Global Gemini development guidelines used across every project on Gemini
- `PROMPTS.md` — Log of all prompts from this development session

## Prerequisites

- **Local development**:
  - Go `1.22+`
  - Node.js `20+` and `npm` `10+`
- **Docker (alternative, no local Go/Node required)**:
  - Docker `24+` (with Docker Compose v2)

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

## Running with Docker

A single multi-stage [Dockerfile](Dockerfile) packages both the built React frontend and the Go backend into one portable container image (also wired in [docker-compose.yml](docker-compose.yml)).

### Option 1: Docker CLI

```bash
docker build -t calculator .
docker run -p 8080:8080 calculator
```

### Option 2: Docker Compose

```bash
docker compose up --build
```

Once running:
- **UI**: open `http://localhost:8080`
- **REST API**: `http://localhost:8080/api/calculate` and `http://localhost:8080/api/health`
- **Optional overrides**: pass `PORT` (e.g. `PORT=9090 docker compose up`) or `CORS_ALLOWED_ORIGIN`.

## Running Tests

### Backend Tests

```bash
cd backend
go test -v -count=1 -cover ./...
go vet ./...
```

### Frontend Tests, Coverage & Build

```bash
cd frontend
npm test
npm run test:coverage
npm run build
```

### Test Coverage

- **Frontend (`@vitest/coverage-v8`, 12 test files / 54 tests)**:
  - **All files**: **94.76%** Statements | **90.99%** Branches | **100%** Functions | **94.76%** Lines
  - `src/api`: 100% Stmts | 97.43% Branches | 100% Funcs | 100% Lines
  - `src/components`: 100% Stmts | 100% Branches | 100% Funcs | 100% Lines
  - `src/hooks`: 87.93% Stmts | 76.25% Branches | 100% Funcs | 87.93% Lines
  - `src/ui`: 100% Stmts | 100% Branches | 100% Funcs | 100% Lines
  - `src/utils`: 100% Stmts | 100% Branches | 100% Funcs | 100% Lines
- **Backend (`go test -count=1 -cover ./...`)**:
  - `calculator/backend/internal/calculator`: **100.0%** of statements
  - `calculator/backend/internal/httpapi`: **94.4%** of statements
  - `calculator/backend/cmd/server`: **50.0%** of statements (`resolveAddr` covered; `main()` HTTP server loop excluded)

## Design Decisions and Assumptions

### Architecture & Separation of Concerns
- **Backend-only calculation**: Every arithmetic operation—binary, chained, unary, and contextual percentage—is executed on the Go backend via `POST /api/calculate`. The frontend handles only input editing, state transitions, display formatting, and error presentation.
- **Zero-dependency Go `1.22` standard library backend**: Built exclusively with the Go standard library (`net/http`, `encoding/json`, `math`, `errors`) split into pure domain logic (`internal/calculator`), HTTP transport/error mapping (`internal/httpapi`), and server bootstrap (`cmd/server`).

### REST API & Error Handling
- **Distinct error taxonomy**: Input validation and JSON decoding failures (`EMPTY_BODY`, `MALFORMED_JSON`, `INVALID_FIELD_TYPE`, `UNKNOWN_FIELD`, `TRAILING_DATA`, `MISSING_OPERATION`, `INVALID_OPERATION`, `MISSING_FIRST_OPERAND`, `MISSING_SECOND_OPERAND`, `UNEXPECTED_OPERAND`, `INVALID_NUMBER`) return `400 Bad Request` (or `413` for >1 MiB payloads). Mathematical edge cases (`DIVISION_BY_ZERO`, `NEGATIVE_SQRT`, `ZERO_NEGATIVE_EXPONENT`, `NON_REAL_RESULT`, `NUMERIC_OVERFLOW`) return `422 Unprocessable Entity`.
- **Method enforcement & JSON everywhere**: `/api/calculate` enforces `POST` (`Allow: POST` on `405`), `/api/health` enforces `GET` (`Allow: GET` on `405`), and unknown routes return `404` JSON (`NOT_FOUND`). Every API and frontend client/network failure uses a consistent `"ERROR: <explanation>"` message format.

### Mathematics & Precision Assumptions
- **Real-number IEEE-754 `float64` domain**: Complex numbers are out of scope; operations producing non-real results such as `(-8) ^ 0.5` or `√(-9)` return distinct `422` errors explaining that the result is not a real number.
- **Not for monetary values (`float64` vs decimal)**: `float64` is used for general-purpose calculator math only; in case of money/currency values, use an exact decimal type (e.g., fixed-point integer cents or a `Decimal` library) rather than `float64` to avoid binary floating-point rounding inaccuracies.
- **Finite & zero normalization**: `NaN` and `±Inf` inputs/outputs are rejected, `-0` is normalized to `0`, and the frontend formats results with `toPrecision(12)` to suppress binary floating-point display artifacts (such as `0.1 + 0.2`).
- **Contextual percentage semantics**: When `%` follows `+` or `−` (e.g., `200 + 10%`), the frontend sends `{ operation: "percent", a: 200, b: 10 }` to the backend's `PercentOf(a, b)` so `200 + 10% = 220` and `200 - 10% = 180`. Standalone (`50% = 0.5`) and multiplicative/divisive expressions (`200 × 50% = 100`) divide by `100`.

### UI / UX & Runtime Assumptions
- **Design system compliance**: Styling follows [DESIGN.md](DESIGN.md) with CSS variables in `frontend/src/ui/tokens.css`, reusable primitives in `frontend/src/ui/` (`Button`, `Key`, `Card`, `Display`, `Alert`), `DM Sans` typography, and automatic light/dark theme support.
- **Fixed calculator & numeral sizing**: Display height, key height, and numeral font size remain constant regardless of result length or history panel state.
- **150 ms delayed loading state**: Duplicate requests are blocked immediately via refs, while the `Calculating…` indicator and disabled keypad state only appear if a backend request takes longer than 150 ms.
- **Ephemeral session history**: Calculation history is capped at 20 steps and stored in client memory for the current session only (no database or `localStorage` persistence).
- **Container & proxy readiness**: The backend reads `HOST`, `PORT`, and `CORS_ALLOWED_ORIGIN` from environment variables, while Vite proxies `/api` to `http://localhost:8080` in development (`VITE_API_URL` overrides this in production/Docker setups).
- **Global Gemini guidelines**: [GEMINI.md](GEMINI.md) is the global `GEMINI.md` file used across every project developed on Gemini (defining parallel subagent execution, unit/integration testing, bug-fixing, and PR/deployment rules).

## Known Limitations / With More Time

- **Large `useCalculator` hook ([useCalculator.ts](frontend/src/hooks/useCalculator.ts))**: Currently combines calculator input state, API request lifecycle/150 ms loading delay, error handling, and 20-step history in one hook (~410 lines, 87.93% statement coverage / 76.25% branch coverage). With more time, it should be split into a pure `useReducer` state machine plus smaller focused hooks (a delayed-loading request controller and a history manager) to simplify state transitions and raise branch coverage.
- **Backend `main()` coverage ([main.go](backend/cmd/server/main.go))**: `calculator/backend/cmd/server` is at 50.0% statement coverage because `main()` invokes the blocking `http.Server.ListenAndServe()` loop directly. With more time, extracting a `run(ctx, addr, handler)` helper with `SIGINT`/`SIGTERM` graceful shutdown (`srv.Shutdown`) would allow full lifecycle unit testing.
- **Open default CORS (`CORS_ALLOWED_ORIGIN="*"`)**: Defaults to `*` for frictionless local development and API testing. For production deployments, `CORS_ALLOWED_ORIGIN` should be restricted to explicit trusted origins (or cross-origin headers omitted when the UI and API share the same container origin), alongside structured request logging and rate limiting.

## API Endpoints

See [API_DOCS.md](API_DOCS.md) for full `cURL` examples and error codes.

- `GET /api/health` (`Allow: GET`) → `200 OK` `{ "status": "ok" }`
- `POST /api/calculate` (`Allow: POST`)
  - Request: `{ "operation": "add" | "subtract" | "multiply" | "divide" | "exponent" | "sqrt" | "percent", "a": number, "b"?: number }`
  - Success (`200 OK`): `{ "operation": string, "a": number, "b"?: number, "result": number }`
  - Validation / Payload Error (`400`, `405`, `413`): `{ "code": string, "error": string }`
  - Math Edge-Case Error (`422`): `{ "code": string, "error": string }` (e.g. `DIVISION_BY_ZERO`, `NEGATIVE_SQRT`, `ZERO_NEGATIVE_EXPONENT`, `NON_REAL_RESULT`, `NUMERIC_OVERFLOW`)
