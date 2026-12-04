# Hello-world HTTP service with JSON responses

## Summary

```text
src/
├── main.go
│   ├── handleHello()    # GET /hello?name=<Name>
│   ├── handleHealth()   # GET /health
│   └── handleNotFound() # JSON 404
└── main_test.go
    ├── TestGreetByName
    ├── TestGreetDefault
    ├── TestNameLengthLimit
    ├── TestHealthEndpoint
    └── TestJsonErrors
```

## Evidence

- **Before:** Empty Go module, no HTTP handlers, no tests.
- **After:** Service listens on `ADDR` (default `:8080`).
  - `GET /hello?name=Alice` → `{"greeting": "Hello, Alice!"}`
  - `GET /hello` → `{"greeting": "Hello, world!"}`
  - `GET /health` → `{"status": "ok"}`
  - `POST /hello` → `{"error": "Method Not Allowed"}` (405)
  - `GET /unknown` → `{"error": "Not Found"}` (404)
  - `GET /hello?name=<101 chars>` → `{"error": "Name too long"}` (400)

## Merge Danger

**Door:** Two-way

**Blast Radius:** New dependency on `net/http` and `encoding/json` in `main`. No breaking changes to existing consumers (as none exist yet).
