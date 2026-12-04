## Standards

1. **Repeated Switches (Hard Violation of Baseline)**: The logic for validating JSON responses (`rec.Code`, `Content-Type`, `json.Unmarshal`, key check) is duplicated across `TestGreeting`, `TestNameLengthLimit`, `TestHealth`, and `TestMethodNotAllowed`. While `assertJSONError` extracts part of this, the success path validation remains scattered. This is a judgement call on the baseline: the repetition is significant and fragile.
2. **Speculative Generality (Judgement Call)**: The `assertJSONError` function accepts `map[string]any` and asserts the `error` field is a non-empty string. However, the diff only uses it for `method not allowed` and `not found` errors which strictly follow this shape. If the spec requires other error formats (e.g., codes), this abstraction might be premature or too rigid. It's a minor smell compared to the duplication.

Findings: 2
Worst: Repeated Switches
