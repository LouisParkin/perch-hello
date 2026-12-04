# Hello-world HTTP service that greets people by Name

Labels: ready-for-agent

## Problem Statement

The project is an empty Go module whose `main` does nothing. A caller who wants to be greeted has nothing to call. Operators have no way to check that the service is up. There is also no agreed, machine-readable response shape for success or failure.

## Solution

Build a small HTTP service using only the Go standard library. A caller sends `GET /hello?name=<Name>` and gets back a JSON **Greeting**, `{"greeting": "Hello, <Name>!"}`. If no **Name** is given, the reply is `{"greeting": "Hello, world!"}`. Bad input and wrong methods get JSON errors. `GET /health` reports `{"status": "ok"}`. The service listens on the address in the `ADDR` environment variable and defaults to `:8080`. As ADR-0001 records, every response body is a JSON object served as `application/json`.

## User Stories

1. As a caller, I want to send `GET /hello?name=Ada` and receive `{"greeting": "Hello, Ada!"}`, so that I am greeted by my **Name**.
2. As a caller, I want the response to have status 200 when I am greeted, so that I can tell it succeeded without reading the body.
3. As a caller, I want every response served as `application/json`, so that my client can always parse the body as JSON.
4. As a caller, I want `GET /hello` with no `name` parameter to return `{"greeting": "Hello, world!"}`, so that I still get a **Greeting** without giving a **Name**.
5. As a caller, I want `GET /hello?name=` (empty) to return `{"greeting": "Hello, world!"}`, so that an empty **Name** is treated the same as a missing one.
6. As a caller, I want a **Name** made only of whitespace to return `{"greeting": "Hello, world!"}`, so that a blank **Name** means nobody in particular.
7. As a caller, I want whitespace at the start and end of my **Name** trimmed, so that `name=%20Ada%20` greets me as `Hello, Ada!`.
8. As a caller, I want all Unicode whitespace trimmed, not just the ASCII space, so that tabs, newlines and non-breaking spaces around my **Name** are ignored too.
9. As a caller, I want whitespace inside my **Name** kept, so that `name=Ada%20Lovelace` greets me as `Hello, Ada Lovelace!`.
10. As a caller, I want **Names** with non-ASCII characters (such as `Zoë` or `李`) greeted as given, so that people of any language can be greeted.
11. As a caller, I want **Names** containing characters such as `/`, `&` or `"` (URL-encoded in the query) greeted correctly, so that unusual **Names** work.
12. As a caller, I want JSON-special characters in my **Name** escaped properly in the response, so that the body is always valid JSON.
13. As a caller, I want a **Name** of up to 100 characters accepted, so that long real names still work.
14. As a caller, I want a **Name** longer than 100 characters to get a 400 with `{"error": "name too long"}`, so that I know why my request was rejected.
15. As a caller, I want the 100-character limit counted in Unicode characters (runes) rather than bytes, so that a non-ASCII **Name** is not rejected early.
16. As a caller, I want the limit checked after trimming, so that whitespace around a 100-character **Name** does not push it over the limit.
17. As a caller, I want a POST, PUT, DELETE, PATCH or any other non-GET method on `/hello` to return 405 with a JSON error body and an `Allow` header, so that I know which methods are supported.
18. As a caller, I want HEAD on `/hello` to be accepted the same way GET is, so that standard HTTP clients and tools behave as expected.
19. As an operator, I want `GET /health` to return 200 with `{"status": "ok"}`, so that I can check that the service is up.
20. As an operator, I want non-GET methods on `/health` to return 405 with a JSON error body and an `Allow` header, as `/hello` does, so that the two endpoints behave the same way.
21. As a caller, I want an unknown path to return 404 with a JSON error body, so that even "not found" responses follow the JSON contract.
22. As an operator, I want to set the listen address with the `ADDR` environment variable, so that I can run the service on whatever host and port I need.
23. As an operator, I want the service to listen on `:8080` when `ADDR` is unset or empty, so that it runs with no configuration.
24. As an operator, I want the service to log when it starts and to exit with an error if it cannot listen, so that I can tell whether startup worked.
25. As a maintainer, I want the service to use only the Go standard library, so that there are no third-party dependencies to track or update.
26. As a maintainer, I want the HTTP behaviour available as an exported handler, so that tests can drive the whole service without opening a network socket.

## Implementation Decisions

- **Stack**: Go 1.23 (as the existing module declares) using only the standard library: `net/http`, `encoding/json`, `strings`, `unicode/utf8`, `os`, and `log/slog` or `log`. No third-party modules.
- **One package**: everything stays in package `main`. It exports a constructor, `NewHandler() http.Handler`, which returns the fully routed handler. `main()` reads `ADDR`, falls back to `:8080` when it is empty, and serves `NewHandler()`. Building the routes inside `main()` is not allowed, because tests have to reach the routes through the exported handler.
- **Routing**: use the standard `http.ServeMux` with Go 1.22+ method patterns (`GET /hello`, `GET /health`). GET patterns also match HEAD.
- **Name handling** (see GLOSSARY.md):
  - Read the **Name** from the `name` query parameter.
  - Trim leading and trailing Unicode whitespace (`strings.TrimSpace` semantics).
  - An empty result after trimming means there is no **Name**, and the **Greeting** is `Hello, world!`.
  - If the trimmed result has more than 100 runes, return 400 `{"error": "name too long"}`. Exactly 100 runes is accepted.
  - Otherwise the **Greeting** is `Hello, <Name>!`, using the trimmed **Name**.
- **API contract**:

  | Request | Status | Body |
  |---|---|---|
  | `GET /hello?name=<Name>` with a valid **Name** | 200 | `{"greeting": "Hello, <Name>!"}` |
  | `GET /hello` with no `name`, an empty one, or a blank one | 200 | `{"greeting": "Hello, world!"}` |
  | `GET /hello?name=<more than 100 runes after trimming>` | 400 | `{"error": "name too long"}` |
  | any method except GET or HEAD on `/hello` | 405 + `Allow: GET, HEAD` | `{"error": "method not allowed"}` |
  | `GET /health` | 200 | `{"status": "ok"}` |
  | any method except GET or HEAD on `/health` | 405 + `Allow: GET, HEAD` | `{"error": "method not allowed"}` |
  | any other path | 404 | `{"error": "not found"}` |

- **JSON everywhere (ADR-0001)**: every response, including 404 and 405, has a JSON object body and `Content-Type: application/json`. The standard router's built-in 404 and 405 send plain-text bodies. The implementation must replace them with JSON responses and keep the `Allow` header on 405. One way to do this is to register catch-all patterns for each path with explicit JSON handlers. Bodies are produced with `encoding/json`, so a **Name** is always escaped correctly. A single shared helper writes JSON so the content type is set the same way everywhere.
- **Configuration**: the only configuration is the `ADDR` environment variable. There are no flags and no config file.
- **Vocabulary**: code, identifiers and messages use **Name** and **Greeting** as GLOSSARY.md defines them. Avoid "user", "person", "message" and "salutation".

## Testing Decisions

- **Good tests** check only external behaviour: the status code, the `Content-Type` header, the `Allow` header where it applies, and the decoded JSON body. They do not touch unexported functions or depend on how the handler is built internally.
- **Prior art**: there are no tests in the repo yet. These will be the first, using the standard `testing` and `net/http/httptest` packages. Table-driven tests suit the many **Name** cases.
- **What gets tested**: only `NewHandler()`. `main()` itself is not tested. Its only logic is the `ADDR` fallback, which is small enough to check by reading it.

## Test seams

There is one seam: **the exported `NewHandler()` `http.Handler`**, driven in-process with `httptest.NewRecorder` and `httptest.NewRequest`. Tests open no network sockets and call no unexported functions. This is the highest seam available and the only one needed. The repo has no existing seams to reuse.

The tests at this seam cover the following behaviour:

- **Greeting a Name**: `GET /hello?name=Ada` returns 200, `application/json` and `{"greeting":"Hello, Ada!"}`.
- **Default greeting**: each of these requests must return exactly 200, `Content-Type: application/json` and the body `{"greeting":"Hello, world!"}`:
  - `GET /hello` with no `name` parameter
  - `GET /hello?name=` (empty)
  - `GET /hello?name=%20%20%20` (spaces only)
  - `GET /hello?name=%09%0A` (tab and newline)
  - a `name` made only of non-ASCII Unicode whitespace, such as U+00A0 (no-break space)
- **Trimming**: whitespace at the start and end is removed, and whitespace inside the **Name** is kept.
- **Unicode and special characters**: non-ASCII **Names**, and **Names** with `/`, `&` or `"`, round-trip correctly through valid JSON.
- **100-character limit**: the limit is counted in runes after trimming. The cases are:
  - Exactly 100 ASCII characters: 200, with the **Greeting** for that **Name**.
  - Exactly 100 multi-byte runes, such as `é` or `李` repeated: 200. This proves the limit counts runes, not bytes.
  - 100 characters with whitespace at both ends: 200, with the trimmed **Name** in the **Greeting**. This proves trimming happens before the check.
  - 101 ASCII characters: 400, `application/json`, and the body `{"error":"name too long"}`.
  - 101 multi-byte runes: 400, with the same body.
- **405 for other methods**: for each of POST, PUT, PATCH, DELETE and OPTIONS, on both `/hello` and `/health`, the response must have:
  - status 405
  - `Content-Type: application/json`
  - a JSON object body with a non-empty `error` field
  - an `Allow` header that lists `GET`
  
  As a control, HEAD on both paths must not return 405.
- **Health**: `GET /health` returns 200, `application/json` and `{"status":"ok"}`.
- **Unknown paths**: these return 404 with a JSON error body and `application/json`.

## Out of Scope

- Any endpoint other than `/hello` and `/health`, such as metrics or a version endpoint.
- Plain-text or content-negotiated responses (ADR-0001 rules them out).
- Flags, config files, TLS, authentication, rate limiting and CORS.
- Graceful shutdown, timeouts tuning, containerisation and deployment.
- Localised or customisable **Greetings**.
- Third-party router, logging or testing libraries.

## Further Notes

- The **Name** rules (counting runes after trimming, trimming all Unicode whitespace) and the error behaviour (JSON 405 with an `Allow` header, HEAD treated as allowed, `/health` handled the same way as `/hello`) are the readings the developer approved at the end of the grill.
- The JSON 404 body follows from that approval: the developer chose JSON for 405, and ADR-0001 says "every response". So the router's plain-text 404 is replaced as well.
- The exact wording of the 404 and 405 errors (`"not found"`, `"method not allowed"`) is this Spec's choice. Tests should check that an `error` field exists rather than relying on that wording, unless the developer fixes it at approval.
