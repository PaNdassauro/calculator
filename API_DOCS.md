# Calculator REST API Documentation (`cURL`)

All endpoints return `Content-Type: application/json`.

## Base URL & Exposure Configuration

Default local base URL: `http://localhost:8080`

Start the server:

```bash
cd backend
go run ./cmd/server
```

Environment variables:

- `HOST` — Interface/IP to bind (default: `""`, listens on all interfaces)
- `PORT` — TCP port (default: `"8080"`)
- `CORS_ALLOWED_ORIGIN` — `Access-Control-Allow-Origin` header value (default: `"*"`)

Example binding to `0.0.0.0:9090`:

```bash
HOST=0.0.0.0 PORT=9090 go run ./cmd/server
```

---

## Allowed Methods

- `POST /api/calculate` — **Allow: `POST`** (`GET`, `PUT`, `DELETE`, etc. return `405 Method Not Allowed` with `Allow: POST`)
- `GET /api/health` — **Allow: `GET`** (other methods return `405 Method Not Allowed` with `Allow: GET`)
- `OPTIONS *` — CORS preflight (`204 No Content`)

---

## Endpoints

### 1. Health Check — `GET /api/health`

```bash
curl -s http://localhost:8080/api/health
```

Response (`200 OK`):

```json
{"status":"ok"}
```

---

### 2. Calculate — `POST /api/calculate`

#### Request JSON Schema

```json
{
  "operation": "add" | "subtract" | "multiply" | "divide" | "exponent" | "sqrt" | "percent",
  "a": 10,
  "b": 5
}
```

- `operation` (string, required): One of `add`, `subtract`, `multiply`, `divide`, `exponent`, `sqrt`, `percent`.
- `a` (number, required): First operand (must be a finite number).
- `b` (number): Required for binary operations (`add`, `subtract`, `multiply`, `divide`, `exponent`); optional for `percent` (omitted computes `a / 100`; provided computes `b%` of `a`, i.e. `a * b / 100`); not allowed for `sqrt` (`400 Bad Request` with `UNEXPECTED_OPERAND`).
- Unknown JSON fields are rejected (`400 Bad Request`).

#### Success Response JSON Schema (`200 OK`)

Binary operations and percentage-of-base (`percent` with `b`) include `b`:

```json
{
  "operation": "add",
  "a": 10,
  "b": 5,
  "result": 15
}
```

Unary `sqrt` and standalone `percent` (without `b`) omit `b`:

```json
{
  "operation": "sqrt",
  "a": 64,
  "result": 8
}
```

---

## Supported Operations (`cURL` Examples)

### Addition (`add`)

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"add","a":10,"b":5}'
```

```json
{"operation":"add","a":10,"b":5,"result":15}
```

### Subtraction (`subtract`)

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"subtract","a":10,"b":5}'
```

```json
{"operation":"subtract","a":10,"b":5,"result":5}
```

### Multiplication (`multiply`)

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"multiply","a":6,"b":7}'
```

```json
{"operation":"multiply","a":6,"b":7,"result":42}
```

### Division (`divide`)

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"divide","a":21,"b":3}'
```

```json
{"operation":"divide","a":21,"b":3,"result":7}
```

### Exponentiation (`exponent`)

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"exponent","a":2,"b":8}'
```

```json
{"operation":"exponent","a":2,"b":8,"result":256}
```

### Square Root (`sqrt`)

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"sqrt","a":64}'
```

```json
{"operation":"sqrt","a":64,"result":8}
```

### Percentage (`percent`)

Standalone percentage (`a / 100`):

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"percent","a":75}'
```

```json
{"operation":"percent","a":75,"result":0.75}
```

Percentage of a base (`a * b / 100`, used by `+` / `−` percentage expressions like `200 + 10%`):

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"percent","a":200,"b":10}'
```

```json
{"operation":"percent","a":200,"b":10,"result":20}
```

---

## Error Responses (`cURL` Examples)

Every error response returns JSON with a machine-readable `code` and a human-readable `"ERROR: ..."` explanation.

### Method Not Allowed (`405` + `Allow: POST`)

```bash
curl -i http://localhost:8080/api/calculate
```

Includes response header `Allow: POST` and body:

```json
{"code":"METHOD_NOT_ALLOWED","error":"ERROR: HTTP method is not allowed for this endpoint."}
```

### Mathematical Edge Cases (`422 Unprocessable Entity`)

**Division by zero (`DIVISION_BY_ZERO`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"divide","a":10,"b":0}'
```

```json
{"code":"DIVISION_BY_ZERO","error":"ERROR: Division by zero is undefined. Use a non-zero divisor."}
```

**Fractional exponent of negative base (`NON_REAL_RESULT`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"exponent","a":-8,"b":0.5}'
```

```json
{"code":"NON_REAL_RESULT","error":"ERROR: Result is not a real number (cannot raise a negative number to a fractional exponent)."}
```

**Square root of negative number (`NEGATIVE_SQRT`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"sqrt","a":-9}'
```

```json
{"code":"NEGATIVE_SQRT","error":"ERROR: Result is not a real number (cannot take the square root of a negative number)."}
```

**Zero raised to negative power (`ZERO_NEGATIVE_EXPONENT`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"exponent","a":0,"b":-2}'
```

```json
{"code":"ZERO_NEGATIVE_EXPONENT","error":"ERROR: Raising zero to a negative power is undefined (equivalent to dividing by zero)."}
```

**Numeric overflow (`NUMERIC_OVERFLOW`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"multiply","a":1e308,"b":2}'
```

```json
{"code":"NUMERIC_OVERFLOW","error":"ERROR: Result exceeds the maximum representable number (numeric overflow)."}
```

### Input & Payload Validation (`400 Bad Request`)

**Empty request body (`EMPTY_BODY`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json"
```

```json
{"code":"EMPTY_BODY","error":"ERROR: Request body is empty. Send a JSON payload with operation and operands."}
```

**Malformed JSON (`MALFORMED_JSON`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"add","a":'
```

```json
{"code":"MALFORMED_JSON","error":"ERROR: Invalid JSON syntax in request body."}
```

**Invalid field type (`INVALID_FIELD_TYPE`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"add","a":"abc","b":2}'
```

```json
{"code":"INVALID_FIELD_TYPE","error":"ERROR: Field 'a' must be a valid number."}
```

**Unknown field (`UNKNOWN_FIELD`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"add","a":1,"b":2,"extra":3}'
```

```json
{"code":"UNKNOWN_FIELD","error":"ERROR: Request contains an unknown field. Only operation, a, and b are allowed."}
```

**Trailing data (`TRAILING_DATA`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"add","a":1,"b":2}{"extra":1}'
```

```json
{"code":"TRAILING_DATA","error":"ERROR: Request body contains unexpected trailing data after the JSON object."}
```

**Missing operation (`MISSING_OPERATION`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"a":1,"b":2}'
```

```json
{"code":"MISSING_OPERATION","error":"ERROR: Operation is required. Choose add, subtract, multiply, divide, exponent, sqrt, or percent."}
```

**Unsupported operation (`INVALID_OPERATION`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"modulo","a":5,"b":2}'
```

```json
{"code":"INVALID_OPERATION","error":"ERROR: Unsupported operation. Use add, subtract, multiply, divide, exponent, sqrt, or percent."}
```

**Missing first operand (`MISSING_FIRST_OPERAND`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"sqrt"}'
```

```json
{"code":"MISSING_FIRST_OPERAND","error":"ERROR: First operand (a) is required."}
```

**Missing second operand (`MISSING_SECOND_OPERAND`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"divide","a":10}'
```

```json
{"code":"MISSING_SECOND_OPERAND","error":"ERROR: Second operand (b) is required for this operation."}
```

**Unexpected second operand (`UNEXPECTED_OPERAND`)**:

```bash
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"sqrt","a":25,"b":5}'
```

```json
{"code":"UNEXPECTED_OPERAND","error":"ERROR: Second operand (b) is not allowed for this operation."}
```

### Other Status Codes

**Unknown route (`404 Not Found`)**:

```bash
curl -s http://localhost:8080/api/unknown
```

```json
{"code":"NOT_FOUND","error":"ERROR: Endpoint not found."}
```

**CORS preflight (`204 No Content`)**:

```bash
curl -i -X OPTIONS http://localhost:8080/api/calculate
```

---

## Error Code Reference

| HTTP Status | `code` | Trigger |
| --- | --- | --- |
| `400` | `EMPTY_BODY` | Request body is empty |
| `400` | `MALFORMED_JSON` | Invalid JSON syntax |
| `400` | `INVALID_FIELD_TYPE` | Field `a`, `b`, or `operation` has wrong JSON type |
| `400` | `UNKNOWN_FIELD` | Unexpected field in JSON object |
| `400` | `TRAILING_DATA` | Extra data after JSON object |
| `400` | `MISSING_OPERATION` | Missing or blank `operation` |
| `400` | `INVALID_OPERATION` | Unsupported `operation` name |
| `400` | `MISSING_FIRST_OPERAND` | Missing `a` |
| `400` | `MISSING_SECOND_OPERAND` | Missing `b` for a binary operation |
| `400` | `UNEXPECTED_OPERAND` | Second operand `b` provided for `sqrt` |
| `400` | `INVALID_NUMBER` | Non-finite number |
| `404` | `NOT_FOUND` | Unknown endpoint path |
| `405` | `METHOD_NOT_ALLOWED` | Disallowed HTTP method (`Allow` header returned) |
| `413` | `BODY_TOO_LARGE` | Request body exceeds 1 MiB |
| `422` | `DIVISION_BY_ZERO` | Division by `0` |
| `422` | `NEGATIVE_SQRT` | Square root of negative number |
| `422` | `ZERO_NEGATIVE_EXPONENT` | `0` raised to negative exponent |
| `422` | `NON_REAL_RESULT` | Negative base raised to fractional exponent (e.g. `(-8)^0.5`) |
| `422` | `NUMERIC_OVERFLOW` | Result exceeds `float64` range |
| `500` | `INTERNAL_ERROR` | Unexpected internal serialization/processing error |
