# 02: Reject Names longer than 100 characters

**What to build:**
Add the length limit to `/hello`. After trimming, count the **Name** in runes (`unicode/utf8`), not bytes. If it has more than 100 runes, respond 400 with `{"error": "name too long"}` and `Content-Type: application/json`, using the shared JSON helper. Exactly 100 runes is accepted and greeted normally. Add table-driven tests at the `NewHandler()` seam.

**Blocked by:** 01

**Rating:** easy — single file change within the main package, no new dependencies, clear test seam via exported handler

**Status:** ready-for-agent

**Acceptance criteria:**
- [ ] A **Name** of exactly 100 ASCII characters returns 200 with the **Greeting** for that **Name**.
- [ ] A **Name** of exactly 100 multi-byte runes (such as `é` or `李` repeated) returns 200, which shows the limit counts runes and not bytes.
- [ ] 100 characters with whitespace at both ends returns 200 with the trimmed **Name** in the **Greeting**, which shows trimming happens before the check.
- [ ] 101 ASCII characters returns 400, `application/json` and the body `{"error":"name too long"}`.
- [ ] 101 multi-byte runes returns 400 with the same body.
- [ ] `go vet ./...` and `go test ./...` pass.
