package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"sync"
	"time"
)

type Monitor struct {
	mu               sync.RWMutex
	healthy          bool
	last             time.Time
	seconds          float64
	checks, failures int
	started          time.Time
	hourly           float64
}

func (m *Monitor) probe(ctx context.Context, client *http.Client, target string) {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return
	}
	res, err := client.Do(req)
	success := err == nil && res.StatusCode >= 200 && res.StatusCode < 300
	if res != nil {
		res.Body.Close()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.checks++
	if !success {
		m.failures++
	}
	m.healthy = success
	m.last = time.Now()
	m.seconds = time.Since(start).Seconds()
}

func (m *Monitor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	up := 0
	if m.healthy && time.Since(m.last) < 45*time.Second {
		up = 1
	}
	switch r.URL.Path {
	case "/health":
		if m.checks == 0 || time.Since(m.last) >= 45*time.Second {
			http.Error(w, "stale", 503)
			return
		}
		fmt.Fprintln(w, "monitor running")
	case "/metrics":
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintf(w, "probe_up %d\nprobe_seconds %.6f\nprobe_total %d\nprobe_failures_total %d\nprojected_monthly_usd %.2f\nestimated_runtime_usd %.6f\n",
			up, m.seconds, m.checks, m.failures, m.hourly*730, time.Since(m.started).Hours()*m.hourly)
	default:
		http.NotFound(w, r)
	}
}

func main() {
	target := os.Getenv("TARGET")
	u, err := url.Parse(target)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		log.Fatal("Set TARGET to an HTTP endpoint")
	}
	rate, err := strconv.ParseFloat(os.Getenv("HOURLY_USD"), 64)
	if err != nil || rate < 0 || math.IsInf(rate, 0) || math.IsNaN(rate) {
		log.Fatal("Provide nonnegative HOURLY_USD")
	}
	monitor := &Monitor{started: time.Now(), hourly: rate}
	client := &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			monitor.probe(context.Background(), client, target)
			<-ticker.C
		}
	}()
	server := http.Server{Addr: ":9091", Handler: monitor, ReadHeaderTimeout: 4 * time.Second, WriteTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
