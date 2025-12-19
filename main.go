package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
	"time"
)

type LoadBalancer struct {
	backends []*url.URL
	counter  uint64
}

func NewLoadBalancer(backendUrls []string) *LoadBalancer {
	var backends []*url.URL
	for _, raw := range backendUrls {
		u, err := url.Parse(raw)
		if err != nil {
			log.Fatal(err)
		}
		backends = append(backends, u)
	}
	return &LoadBalancer{backends: backends}
}

func (lb *LoadBalancer) nextBackend() *url.URL {
	idx := atomic.AddUint64(&lb.counter, 1)
	return lb.backends[idx%uint64(len(lb.backends))]
}

func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	backend := lb.nextBackend()
	proxy := httputil.NewSingleHostReverseProxy(backend)

	// Wrap the ResponseWriter to capture status code
	lrw := &loggingResponseWriter{w, http.StatusOK}

	proxy.ErrorHandler = func(w http.ResponseWriter, req *http.Request, err error) {
		log.Printf("[ERROR] Failed to reach backend %s: %v", backend, err)
		http.Error(w, "Backend unreachable", http.StatusBadGateway)
	}

	proxy.ServeHTTP(lrw, r)

	duration := time.Since(start)
	log.Printf("[INFO] %s %s -> %s | Status: %d | Duration: %v",
		r.Method, r.URL.Path, backend, lrw.statusCode, duration)
}

// loggingResponseWriter wraps http.ResponseWriter to capture status code
type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

func main() {
	backends := []string{
		"http://localhost:8081",
		"http://localhost:8082",
		"http://localhost:8083",
	}

	lb := NewLoadBalancer(backends)

	log.Println("Load balancer running on :8000")
	log.Fatal(http.ListenAndServe(":8000", lb))
}
