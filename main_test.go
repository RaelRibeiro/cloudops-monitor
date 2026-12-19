package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMetrics(t *testing.T) {
	m := Monitor{started: time.Now(), hourly: 0.1}
	for _, status := range []int{200, 503} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(status) }))
		m.probe(context.Background(), server.Client(), server.URL)
		server.Close()
	}
	w := httptest.NewRecorder()
	m.ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
	for _, value := range []string{"probe_up 0", "probe_total 2", "probe_failures_total 1", "projected_monthly_usd 73.00"} {
		if !strings.Contains(w.Body.String(), value) {
			t.Fatal(w.Body.String())
		}
	}
	m.last = time.Now().Add(-time.Minute)
	w = httptest.NewRecorder()
	m.ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
}

func BenchmarkMetrics(b *testing.B) {
	m := Monitor{started: time.Now()}
	req := httptest.NewRequest("GET", "/metrics", nil)
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			m.ServeHTTP(httptest.NewRecorder(), req)
		}
	})
}
