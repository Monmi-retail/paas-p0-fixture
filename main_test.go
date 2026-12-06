package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func capture(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() { log.SetOutput(nil) })
	return &buf
}

func get(h http.Handler, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestPortFollowsPORTAndFallsBackTo8080(t *testing.T) {
	for in, want := range map[string]string{"": "8080", "3000": "3000", "80": "80", "0": "8080", "70000": "8080", "abc": "8080", "-1": "8080"} {
		if got := port(in); got != want {
			t.Errorf("port(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRoutes(t *testing.T) {
	capture(t)
	t.Setenv("APP_VERSION", "v1")
	t.Setenv("STORE_MARKER", "")
	t.Setenv("HEALTH_MODE", "")
	h := handler()
	if rec := get(h, "/healthz"); rec.Code != 200 || rec.Body.String() != "ok" {
		t.Errorf("healthz: %d %q", rec.Code, rec.Body.String())
	}
	if rec := get(h, "/version"); rec.Code != 200 || !strings.HasPrefix(rec.Body.String(), "v1") {
		t.Errorf("version: %d %q", rec.Code, rec.Body.String())
	}
	if rec := get(h, "/"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "monmi p0 fixture v1") {
		t.Errorf("root: %d %q", rec.Code, rec.Body.String())
	}
	if rec := get(h, "/nope"); rec.Code != 404 {
		t.Errorf("unknown path: %d", rec.Code)
	}
	if rec := get(h, "/load"); rec.Code != 200 {
		t.Errorf("load: %d", rec.Code)
	}
}

func TestBadHealthModeFailsTheProbe(t *testing.T) {
	capture(t)
	t.Setenv("HEALTH_MODE", "fail")
	if rec := get(handler(), "/healthz"); rec.Code != 500 {
		t.Errorf("fail mode answered %d", rec.Code)
	}
}

func TestEveryRequestWritesOneLogLineWithoutQueryOrHeaders(t *testing.T) {
	buf := capture(t)
	t.Setenv("HEALTH_MODE", "")
	h := handler()
	req := httptest.NewRequest(http.MethodGet, "/version?token=SECRET-VALUE", nil)
	req.Header.Set("Authorization", "Bearer SECRET-VALUE")
	h.ServeHTTP(httptest.NewRecorder(), req)
	get(h, "/healthz")
	get(h, "/nope")
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("want one line per request, got %d: %q", len(lines), buf.String())
	}
	if !strings.Contains(lines[0], `"path":"/version"`) || !strings.Contains(lines[0], `"status":200`) {
		t.Errorf("first line: %s", lines[0])
	}
	if !strings.Contains(lines[2], `"status":404`) {
		t.Errorf("third line: %s", lines[2])
	}
	if strings.Contains(buf.String(), "SECRET-VALUE") {
		t.Errorf("a query value or header leaked into the log: %s", buf.String())
	}
}

func TestLongPathsAreCapped(t *testing.T) {
	buf := capture(t)
	get(handler(), "/"+strings.Repeat("a", 500))
	if n := len(buf.String()); n > 400 {
		t.Errorf("log line is %d bytes", n)
	}
}

func TestTheStoreMarkerIsOnEveryLine(t *testing.T) {
	buf := capture(t)
	t.Setenv("STORE_MARKER", "store-a-marker")
	get(handler(), "/healthz")
	if !strings.Contains(buf.String(), `"marker":"store-a-marker"`) {
		t.Errorf("marker missing: %s", buf.String())
	}
}
