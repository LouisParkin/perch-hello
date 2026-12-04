# 01: Greet a caller by Name through an exported handler

**What to build:**
The end-to-end tracer for the service. In package `main`, add the exported `NewHandler() http.Handler`, which returns the fully routed handler built on `http.ServeMux` with the method pattern `GET /hello`. Add one shared helper that writes a JSON object body with `Content-Type: application/json`. `GET /hello?name=<Name>` returns 200 and `{"greeting": "Hello, <Name>!"}`. The **Name** is trimmed with `strings.TrimSpace` semantics, so all Unicode whitespace at both ends goes. Inner whitespace is kept. A missing, empty or blank **Name** gives `{"greeting": "Hello, world!"}`. Bodies are produced with `encoding/json`. `main()` reads `ADDR`, falls back to `:8080` when it is empty, logs at startup and exits with an error if it cannot listen. It serves `NewHandler()` and does not build routes itself. Use only the standard library and the GLOSSARY.md vocabulary (**Name**, **Greeting**). Add the repo's first tests: table-driven, using `httptest`, driving only `NewHandler()`.

**Blocked by:** None (can start immediately)

**Rating:** easy — one module, no new dependency, an obvious test seam

**Status:** ready-for-agent

**Acceptance criteria:**
- [ ] `GET /hello?name=Ada` returns 200, `Content-Type: application/json` and the body `{"greeting":"Hello, Ada!"}`.
- [ ] `GET /hello`, `?name=`, `?name=%20%20%20`, `?name=%09%0A` and a `name` of only U+00A0 each return 200 and `{"greeting":"Hello, world!"}`.
- [ ] `name=%20Ada%20` gives `Hello, Ada!`, and `Ada%20Lovelace` gives `Hello, Ada Lovelace!`.
- [ ] Non-ASCII **Names** (`Zoë`, `李`) and **Names** containing `/`, `&` or `"` (URL-encoded) round-trip through valid JSON.
- [ ] HEAD on `/hello` is accepted and does not return 405.
- [ ] `main()` uses `ADDR` and defaults to `:8080` when it is unset or empty. It logs on start and exits with an error if listening fails.
- [ ] Only the standard library is used, so `go.mod` has no dependencies.
- [ ] Tests exercise only `NewHandler()`, with no network socket and no unexported functions. `go vet ./...` and `go test ./...` pass.
