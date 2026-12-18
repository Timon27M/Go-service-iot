package analytics

import (
	"math"
	"sync"

	"simple-service/internal/metrics"
)

const WindowSize = 50

type Event struct {
	Timestamp int64   `json:"timestamp"`
	CPU       float64 `json:"cpu"`
	RPS       float64 `json:"rps"`
}

type Result struct {
	RollingAvg float64 `json:"rolling_avg"`
	ZScore     float64 `json:"z_score"`
	IsAnomaly  bool    `json:"is_anomaly"`
	WindowLen  int     `json:"window_len"`
	Mean       float64 `json:"mean"`
	Std        float64 `json:"std"`
}

type Engine struct {
	mu        sync.Mutex
	window    []float64
	events    int
	anomalies int
}

func NewEngine() *Engine {
	return &Engine{window: make([]float64, 0, WindowSize)}
}

func (e *Engine) Add(ev Event) Result {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.events++
	metrics.RPS.Inc()

	e.window = append(e.window, ev.RPS)
	if len(e.window) > WindowSize {
		e.window = e.window[1:]
	}

	mean := e.mean()
	std := e.std(mean)

	z := 0.0
	if std > 0 {
		z = (ev.RPS - mean) / std
	}
	isAnomaly := math.Abs(z) > 2.0

	if isAnomaly {
		e.anomalies++
		metrics.AnomalyTotal.Inc()
	}
	if e.events > 0 {
		metrics.AnomalyRate.Set(float64(e.anomalies) / float64(e.events))
	}

	return Result{
		RollingAvg: mean,
		ZScore:     z,
		IsAnomaly:  isAnomaly,
		WindowLen:  len(e.window),
		Mean:       mean,
		Std:        std,
	}
}

func (e *Engine) mean() float64 {
	if len(e.window) == 0 {
		return 0
	}
	var sum float64
	for _, v := range e.window {
		sum += v
	}
	return sum / float64(len(e.window))
}

func (e *Engine) std(mean float64) float64 {
	if len(e.window) < 2 {
		return 0
	}
	var sumSq float64
	for _, v := range e.window {
		d := v - mean
		sumSq += d * d
	}
	return math.Sqrt(sumSq / float64(len(e.window)))
}

func (e *Engine) Snapshot() Result {
	e.mu.Lock()
	defer e.mu.Unlock()
	mean := e.mean()
	std := e.std(mean)
	return Result{
		RollingAvg: mean,
		Mean:       mean,
		Std:        std,
		WindowLen:  len(e.window),
	}
}