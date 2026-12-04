# Code review: Spec axis

Fixed point: `a6530836c745b786588badd2ba55b0cca69ba998` (plan Checkpoint). Diff: `git diff a6530836c745b786588badd2ba55b0cca69ba998...HEAD` (commits implement/01–04).
Spec: `.scratch/build-a-hello-world-http-service-that-greets-people-by-name/spec.md`.

The Standards axis is covered by a separate run and is not reviewed here.

## Spec

**Verdict: the diff implements the Spec faithfully.** No requirements are missing, nothing is out of scope, and no implemented behaviour is wrong. There is one low-severity edge case, listed under (c).

### (a) Missing or partial requirements

None. Each requirement checked against the diff:

- `NewHandler() http.Handler` is exported, everything is in package `main`, and the routes are built in `NewHandler`, not in `main()` (Implementation Decisions, "One package"). ✓
- `http.ServeMux` uses the `GET /hello` and `GET /health` method patterns, so HEAD is served by the GET handlers (stories 18 and 20). ✓
- Name handling: `strings.TrimSpace` runs first, then the `utf8.RuneCountInString(name) > 100` check gives 400 `{"error":"name too long"}`, then an empty Name falls back to `world`. Exactly 100 runes is accepted (stories 5–9 and 13–16). ✓
- 405: the catch-all `/hello` and `/health` patterns send JSON `{"error":"method not allowed"}` with `Allow: GET, HEAD`, which matches the contract table. ✓
- 404: the `/` catch-all sends JSON `{"error":"not found"}`. This covers `/hello/extra` and `/health/` too (story 21). ✓
- A single `writeJSON` helper sets `Content-Type: application/json` and encodes with `encoding/json`, so every response is JSON and Names are escaped (ADR-0001, story 12). ✓
- `ADDR` falls back to `:8080` when empty. Startup is logged, and `log.Fatalf` runs when listening fails (stories 22–24). ✓
- Only the standard library is used (story 25). ✓
- Test seams: every Spec-listed case is driven through `NewHandler()` with `httptest`:
  - the default-greeting variants, including U+00A0
  - trimming and inner whitespace
  - Unicode names and names with `/`, `&` and `"`
  - the 100 and 101 cases in ASCII, `é` and `李`, plus the padded 100 case
  - 405 for POST, PUT, PATCH, DELETE and OPTIONS on both paths, with an `Allow` check for `GET`
  - the HEAD control
  - health
  - unknown paths

  The 404 and 405 tests check only that a non-empty `error` field exists, as Further Notes asks ("Tests should check that an `error` field exists rather than relying on that wording"). ✓

### (b) Scope creep

None that affects behaviour. One test case was not listed in the Spec: `101 padded with whitespace`. It is consistent with "the limit checked after trimming" (story 16).

### (c) Implemented, but possibly wrong

1. **Low severity, judgement call: path-cleaning redirects are not JSON.** The Spec says: "every response, including 404 and 405, has a JSON object body and `Content-Type: application/json`" (JSON everywhere, ADR-0001). `http.ServeMux` sends its own 301 redirect, with an HTML/plain body, for unclean paths such as `//hello` or `/hello/../hello`. The diff does not intercept these. The Spec's contract table lists only 200, 400, 405 and 404, and it names only the router's built-in 404 and 405 as things to replace. So this may be acceptable as written. It is still a literal gap against "every response". If strict conformance is wanted, the mux could be wrapped, or paths could be cleaned before routing, so that these requests get a JSON 404 or a JSON redirect.

Total Spec findings: 1 (low severity). The worst issue is that ServeMux's path-cleaning redirect sends a non-JSON body, which conflicts with the literal wording of ADR-0001's "every response".
