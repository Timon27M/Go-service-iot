package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"simple-service/internal/analytics"
	"simple-service/internal/cache"
	"simple-service/internal/metrics"
	"simple-service/internal/simulator"
)

type Handler struct {
	engine *analytics.Engine
	cache  *cache.Cache
}

func New(engine *analytics.Engine, c *cache.Cache) *Handler {
	return &Handler{engine: engine, cache: c}
}

// POST /metrics — приём события {timestamp, cpu, rps}
func (h *Handler) PostMetrics(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	defer func() {
		metrics.RequestDuration.Observe(time.Since(start).Seconds())
	}()

	var ev analytics.Event
	if err := json.NewDecoder(r.Body).Decode(&ev); err != nil {
		http.Error(w, "bad json: "+err.Error(), http.StatusBadRequest)
		return
	}

	res := h.engine.Add(ev)

	// кладём последний результат в кэш
	_ = h.cache.Set(r.Context(), "analyze:latest", res)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(res)
}

// GET /analyze?cache=1|0 — возвращает аналитику; cache=1 читает из Redis
func (h *Handler) Analyze(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	defer func() {
		metrics.RequestDuration.Observe(time.Since(start).Seconds())
	}()

	useCache := r.URL.Query().Get("cache") != "0"

	w.Header().Set("Content-Type", "application/json")

	if useCache {
		var res analytics.Result
		ok, err := h.cache.Get(r.Context(), "analyze:latest", &res)
		if err == nil && ok {
			metrics.CacheHits.Inc()
			_ = json.NewEncoder(w).Encode(res)
			return
		}
		metrics.CacheMisses.Inc()
	}

	// без кэша — считаем снапшот (или можно пересчитать по окну)
	res := h.engine.Snapshot()
	_ = h.cache.Set(r.Context(), "analyze:latest", res)
	_ = json.NewEncoder(w).Encode(res)
}

// POST /simulate?n=1000&seed=42&anomalies=25 — генерирует синтетику и прогоняет через движок
func (h *Handler) Simulate(w http.ResponseWriter, r *http.Request) {
	n := 1000
	if v := r.URL.Query().Get("n"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			n = parsed
		}
	}
	seed := int64(42)
	if v := r.URL.Query().Get("seed"); v != "" {
		if parsed, err := strconv.ParseInt(v, 10, 64); err == nil {
			seed = parsed
		}
	}
	anomalies := 25
	if v := r.URL.Query().Get("anomalies"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			anomalies = parsed
		}
	}

	points, _ := simulator.Generate(n, seed, anomalies)
	for _, p := range points {
		h.engine.Add(analytics.Event{
			Timestamp: p.Timestamp,
			CPU:       p.CPU,
			RPS:       p.RPS,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"generated": n,
		"anomalies": anomalies,
		"seed":      seed,
	})
}

// GET /healthz
func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := h.cache.Ping(ctx); err != nil {
		http.Error(w, "redis: "+err.Error(), http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}