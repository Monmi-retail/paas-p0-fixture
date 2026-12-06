// Fixture application of the P0 exit test and of the first-app smoke. Standard library only, no secrets, no vendor names.
//
// Contract with the platform: it listens on $PORT (the platform sets it to the service port; 8080 when unset), answers
// GET /healthz with 200, and writes ONE JSON log line per request (method, path without query, status, duration).
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

var commit = "unknown"

// version is what /version answers: APP_VERSION (set per commit in the Dockerfile: v1, v2, bad), else the build commit.
func version() string {
	if v := os.Getenv("APP_VERSION"); v != "" {
		return v
	}
	return commit
}

// port returns the listen port from PORT: a whole number 1..65535, else 8080.
func port(env string) string {
	if n, err := strconv.Atoi(env); err == nil && n >= 1 && n <= 65535 {
		return strconv.Itoa(n)
	}
	return "8080"
}

// statusWriter remembers the status code a handler wrote.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// logged writes one line per request after it is served. Only the method, the path (no query string, capped) and the
// outcome are logged: never headers, cookies or bodies.
// STORE_MARKER (a non-secret per-store test string, T9) is part of every line so one store's lines can be recognised.
func logged(next http.Handler, marker string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		path := r.URL.Path
		if len(path) > 200 {
			path = path[:200]
		}
		log.Printf(`{"event":"request","method":%q,"path":%q,"status":%d,"ms":%d,"marker":%q}`, r.Method, path, sw.status, time.Since(start).Milliseconds(), marker)
	})
}

func handler() http.Handler {
	mode := os.Getenv("HEALTH_MODE")
	marker := os.Getenv("STORE_MARKER")
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		switch mode {
		case "fail":
			http.Error(w, "unhealthy", http.StatusInternalServerError)
		case "slow":
			time.Sleep(10 * time.Second)
			fmt.Fprint(w, "ok")
		default:
			fmt.Fprint(w, "ok")
		}
	})
	mux.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s %s", version(), marker)
	})
	mux.HandleFunc("/load", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})
	// Everything else (including "/") answers a short banner, so the first-app smoke can fetch the bare address.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, "monmi p0 fixture %s\n", version())
	})
	return logged(mux, marker)
}

func main() {
	addr := ":" + port(os.Getenv("PORT"))
	srv := &http.Server{Addr: addr, Handler: handler(), ReadHeaderTimeout: 5 * time.Second}
	log.Printf(`{"event":"fixture_started","version":%q,"addr":%q}`, version(), addr)

	// A rollout sends SIGTERM: finish in-flight requests instead of dropping them (no 5xx during a redeploy).
	done := make(chan struct{})
	go func() {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, syscall.SIGTERM, os.Interrupt)
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		close(done)
	}()
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
	<-done
	log.Printf(`{"event":"fixture_stopped"}`)
}
