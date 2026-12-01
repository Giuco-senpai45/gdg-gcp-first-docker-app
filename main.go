// hello is a tiny web service that describes the container it runs in.
// Standard library only. Written for the workshop
// "First Docker app on Google Cloud in 45 minutes".
package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"
)

// message is what the page greets you with. Change it and deploy again:
// that gives you a second revision to split traffic with.
const message = "Hello from my first container!"

// The page is compiled into the binary, so the image needs no other file.
//
//go:embed index.html
var page []byte

var (
	started  = time.Now()
	instance = newInstanceID() // unique per running container
	served   atomic.Int64      // lives in memory, so it is per instance
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("GET /stats", stats)
	mux.HandleFunc("GET /burst", burst)

	// Cloud Run tells us where to listen through $PORT. An address
	// without a host means 0.0.0.0, which is what the contract asks for.
	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// ctx is cancelled when SIGTERM (docker stop, Cloud Run) or Ctrl+C
	// arrives. This only works if the server is PID 1: see CMD ["..."].
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	go func() {
		log.Printf("instance %s listening on %s", instance, srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	<-ctx.Done()
	log.Printf("instance %s asked to stop after %s, draining requests",
		instance, time.Since(started).Round(time.Second))

	// Cloud Run waits 10 seconds after SIGTERM, so finish in under that.
	drain, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := srv.Shutdown(drain); err != nil {
		log.Printf("shutdown: %v", err)
	}
	log.Printf("instance %s says goodbye", instance)
}

// home serves the embedded page.
func home(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(page)
}

// stats reports who is answering: which revision, which instance, and
// how the Go runtime sees the container it was given.
func stats(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"message":    message,
		"service":    env("K_SERVICE", "local"),
		"revision":   env("K_REVISION", "local"),
		"instance":   instance,
		"uptime_ms":  time.Since(started).Milliseconds(),
		"served":     served.Add(1),
		"goroutines": runtime.NumGoroutine(),
		"gomaxprocs": runtime.GOMAXPROCS(0), // follows the cgroup CPU limit
		"num_cpu":    runtime.NumCPU(),      // what the machine has
		"go":         runtime.Version(),
	})
}

// burst starts n goroutines, holds them all at a gate, releases them at
// once and adds up what they send back over a channel.
func burst(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.URL.Query().Get("n"))
	if err != nil || n < 1 {
		n = 10_000
	}
	n = min(n, 50_000) // a parked goroutine costs about 3 kB of memory

	start := time.Now()
	gate := make(chan struct{}) // closing it wakes every goroutine
	results := make(chan int)   // unbuffered: each send meets a receive

	for i := range n {
		go func() {
			<-gate
			results <- i % 7
		}()
	}
	alive := runtime.NumGoroutine() // all n are parked on the gate now
	close(gate)

	sum := 0
	for range n {
		sum += <-results
	}

	writeJSON(w, map[string]any{
		"started":    n,
		"alive":      alive,
		"sum":        sum,
		"elapsed_ms": float64(time.Since(start).Microseconds()) / 1000,
		"instance":   instance,
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func newInstanceID() string {
	b := make([]byte, 3)
	rand.Read(b) // crypto/rand.Read never fails
	return hex.EncodeToString(b)
}
