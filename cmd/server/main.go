package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"simple-service/internal/analytics"
	"simple-service/internal/cache"
	"simple-service/internal/handler"
)

func main() {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "127.0.0.1:6379" // локальный port-forward
	}

	engine := analytics.NewEngine()
	c := cache.New(redisAddr, 5*time.Second)

	// проверяем Redis на старте
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := c.Ping(ctx); err != nil {
		log.Printf("WARN: redis ping failed: %v (will retry per-request)", err)
	}

	h := handler.New(engine, c)

	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", h.PostMetrics)
	mux.HandleFunc("/analyze", h.Analyze)
	mux.HandleFunc("/simulate", h.Simulate)
	mux.HandleFunc("/healthz", h.Healthz)
	mux.Handle("/prom", promhttp.Handler())

	addr := ":8080"
	log.Printf("listening on %s, redis=%s", addr, redisAddr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}