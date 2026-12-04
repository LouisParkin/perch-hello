# JSON responses rather than plain text

Every response, including errors and the health check, has a JSON object body (`{"greeting": ...}`, `{"error": ...}`, `{"status": ...}`) served as `application/json`. A hello-world could just reply with the plain text `Hello, Ada!`, and that was the first thing proposed. We chose JSON so that successes and errors have the same machine-readable shape, and so that fields can be added later without breaking clients. Clients will parse the body as JSON from day one, so switching formats later would be a breaking change.

## Considered Options

- **Plain text** (`Hello, Ada!`): the simplest option, but errors would have no structure and the format can't grow.
- **JSON**: chosen.
