# 03: Health endpoint

**What to build:**
Register `GET /health` in `NewHandler()`. It returns 200 and `{"status": "ok"}` as `application/json`, using the shared JSON helper. GET patterns also match HEAD. Add tests at the `NewHandler()` seam.

**Blocked by:** 01

**Rating:** easy — single module, no new dependencies, obvious test seam via NewHandler

**Status:** ready-for-agent

**Acceptance criteria:**
- [ ] `GET /health` returns 200, `Content-Type: application/json` and the body `{"status":"ok"}`.
- [ ] HEAD on `/health` does not return 405.
- [ ] `go vet ./...` and `go test ./...` pass.
