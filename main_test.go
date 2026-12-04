package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func do(method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestGreeting(t *testing.T) {
	tests := []struct {
		name  string
		query string // raw query string
		want  string // expected greeting
	}{
		{"name given", "name=Ada", "Hello, Ada!"},
		{"missing name", "", "Hello, world!"},
		{"empty name", "name=", "Hello, world!"},
		{"spaces only", "name=%20%20%20", "Hello, world!"},
		{"tab and newline", "name=%09%0A", "Hello, world!"},
		{"no-break space only", "name=%C2%A0", "Hello, world!"},
		{"surrounding spaces trimmed", "name=%20Ada%20", "Hello, Ada!"},
		{"surrounding no-break spaces trimmed", "name=%C2%A0Ada%C2%A0", "Hello, Ada!"},
		{"inner whitespace kept", "name=Ada%20Lovelace", "Hello, Ada Lovelace!"},
		{"accented", "name=" + url.QueryEscape("Zoë"), "Hello, Zoë!"},
		{"cjk", "name=" + url.QueryEscape("李"), "Hello, 李!"},
		{"slash", "name=" + url.QueryEscape("a/b"), "Hello, a/b!"},
		{"ampersand", "name=" + url.QueryEscape("a&b"), "Hello, a&b!"},
		{"quote", "name=" + url.QueryEscape(`a"b`), `Hello, a"b!`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(http.MethodGet, "/hello?"+tc.query)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("Content-Type = %q, want application/json", ct)
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
			}
			if len(body) != 1 || body["greeting"] != tc.want {
				t.Fatalf("body = %v, want greeting %q", body, tc.want)
			}
		})
	}
}

func TestGreetingExactBody(t *testing.T) {
	rec := do(http.MethodGet, "/hello?name=Ada")
	if got, want := rec.Body.String(), `{"greeting":"Hello, Ada!"}`; got != want && got != want+"\n" {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestNameLengthLimit(t *testing.T) {
	rep := strings.Repeat
	tests := []struct {
		name     string
		input    string
		wantCode int
		wantName string // name expected in the greeting when 200
	}{
		{"100 ascii", rep("a", 100), 200, rep("a", 100)},
		{"100 e-acute", rep("é", 100), 200, rep("é", 100)},
		{"100 cjk", rep("李", 100), 200, rep("李", 100)},
		{"100 padded with whitespace", "  \t" + rep("a", 100) + "  ", 200, rep("a", 100)},
		{"101 ascii", rep("a", 101), 400, ""},
		{"101 e-acute", rep("é", 101), 400, ""},
		{"101 cjk", rep("李", 101), 400, ""},
		{"101 padded with whitespace", " " + rep("a", 101) + " ", 400, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(http.MethodGet, "/hello?name="+url.QueryEscape(tc.input))
			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantCode)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("Content-Type = %q, want application/json", ct)
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
			}
			if tc.wantCode == http.StatusOK {
				if want := "Hello, " + tc.wantName + "!"; len(body) != 1 || body["greeting"] != want {
					t.Fatalf("body = %v, want greeting %q", body, want)
				}
				return
			}
			if len(body) != 1 || body["error"] != "name too long" {
				t.Fatalf("body = %v, want error %q", body, "name too long")
			}
		})
	}
}

func TestHeadIsAllowed(t *testing.T) {
	rec := do(http.MethodHead, "/hello?name=Ada")
	if rec.Code == http.StatusMethodNotAllowed {
		t.Fatalf("HEAD /hello returned 405")
	}
}

func TestHealth(t *testing.T) {
	rec := do(http.MethodGet, "/health")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
	}
	if len(body) != 1 || body["status"] != "ok" {
		t.Fatalf("body = %v, want {status: ok}", body)
	}
}

func assertJSONError(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d", rec.Code, wantStatus)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
	}
	if msg, ok := body["error"].(string); !ok || msg == "" {
		t.Fatalf("body = %v, want non-empty error field", body)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	for _, path := range []string{"/hello", "/health"} {
		for _, method := range []string{"POST", "PUT", "PATCH", "DELETE", "OPTIONS"} {
			t.Run(method+" "+path, func(t *testing.T) {
				rec := do(method, path)
				assertJSONError(t, rec, http.StatusMethodNotAllowed)
				if allow := rec.Header().Get("Allow"); !strings.Contains(allow, "GET") {
					t.Fatalf("Allow = %q, want it to list GET", allow)
				}
			})
		}
	}
}

func TestNotFound(t *testing.T) {
	for _, path := range []string{"/nope", "/", "/hello/extra", "/health/"} {
		for _, method := range []string{"GET", "POST"} {
			t.Run(method+" "+path, func(t *testing.T) {
				assertJSONError(t, do(method, path), http.StatusNotFound)
			})
		}
	}
}

func TestHeadNotMethodNotAllowed(t *testing.T) {
	for _, path := range []string{"/hello", "/health"} {
		if code := do(http.MethodHead, path).Code; code == http.StatusMethodNotAllowed {
			t.Fatalf("HEAD %s returned 405", path)
		}
	}
}

func TestHealthHeadIsAllowed(t *testing.T) {
	rec := do(http.MethodHead, "/health")
	if rec.Code == http.StatusMethodNotAllowed {
		t.Fatalf("HEAD /health returned 405")
	}
}
