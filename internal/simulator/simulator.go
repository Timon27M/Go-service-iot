package simulator

import (
	"math"
	"math/rand"
)

type Point struct {
	Timestamp int64   `json:"timestamp"`
	CPU       float64 `json:"cpu"`
	RPS       float64 `json:"rps"`
	IsAnomaly bool    `json:"is_anomaly"`
}

// Generate создаёт синтетический ряд: синус + шум, с вставленными аномалиями.
// seed фиксирован для воспроизводимости. Возвращает точки и индексы аномалий.
func Generate(n int, seed int64, anomalyCount int) ([]Point, []int) {
	rng := rand.New(rand.NewSource(seed))
	points := make([]Point, 0, n)
	anomalyIdx := make([]int, 0, anomalyCount)

	// выбираем случайные индексы для аномалий (не в начале, чтобы окно успело набраться)
	used := map[int]bool{}
	for len(anomalyIdx) < anomalyCount {
		idx := 50 + rng.Intn(n-50)
		if used[idx] {
			continue
		}
		used[idx] = true
		anomalyIdx = append(anomalyIdx, idx)
	}

	for i := 0; i < n; i++ {
		base := 500 + 150*math.Sin(float64(i)/20.0) + rng.NormFloat64()*20
		cpu := 30 + 10*math.Sin(float64(i)/15.0) + rng.NormFloat64()*3
		isAnomaly := used[i]
		if isAnomaly {
			base += 400 + rng.Float64()*200 // выброс вверх
			cpu += 25 + rng.Float64()*10
		}
		points = append(points, Point{
			Timestamp: int64(i),
			CPU:       cpu,
			RPS:       base,
			IsAnomaly: isAnomaly,
		})
	}
	return points, anomalyIdx
}