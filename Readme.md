## Быстрый старт (локально)
1. Клонировать репозиторий

git clone https://github.com/Timon27M/Go-service-iot

cd go-service-itg

2. Установить зависимости

go mod tidy

3. Запустить Redis (локально или через Minikube)

Если Redis уже развёрнут в Minikube, пробрось порт:

kubectl port-forward -n monitoring svc/redis 6379:6379 --address 127.0.0.1

Если Redis локально в Docker:

docker run -d --name redis -p 6379:6379 redis:7-alpine

4. Запустить Go-сервис

go run ./cmd/server

По умолчанию сервис слушает :8080 и подключается к Redis по 127.0.0.1:6379. Адрес Redis можно переопределить переменной окружения:

$env:REDIS_ADDR="127.0.0.1:6379"
go run ./cmd/server

## Стек

    Go 1.27 — HTTP-сервис, goroutines, стандартная библиотека

    Redis 7 — кэш результатов аналитики (TTL 5 с)

    Prometheus — сбор метрик (prometheus/client_golang)

    Grafana — визуализация (3 дашборда + импортированный 4701)

    Kubernetes (Minikube) — Deployment, Service, HPA, Ingress

    Docker / Docker Hub

    hey — нагрузочное тестирование

## Краткое описание структуры проекта

1) cmd/server/main.go — точка входа сервиса: инициализация HTTP-роутинга (/metrics, /analyze, /simulate, /healthz, /prom), подключение к Redis через переменную окружения REDIS_ADDR, запуск сервера на порту :8080. Предназначение: собирает все компоненты вместе и запускает приложение.

2) internal/analytics/analytics.go — модуль статистической аналитики: скользящее среднее (rolling average) по окну из 50 событий, расчёт стандартного отклонения, z-score с порогом |z| > 2 для детекции аномалий, потокобезопасная работа с окном через мьютекс. Предназначение: в этом сервисе отвечает за сглаживание нагрузки и выявление резких выбросов метрик.

3) internal/cache/redis.go — клиент Redis: методы Set, Get, Ping, установка TTL 5 секунд для ключа analyze:latest, сериализация/десериализация JSON. Предназначение: в этом сервисе используется для кэширования результатов аналитики, чтобы /analyze мог возвращать готовый ответ без пересчёта.

4) internal/handler/handler.go — HTTP-обработчики: PostMetrics (приём события {timestamp, cpu, rps} и вызов движка аналитики), Analyze (чтение из кэша или пересчёт Snapshot()), Simulate (генерация синтетики), Healthz (пинг Redis), а также обёртка для экспозиции метрик Prometheus. Предназначение: в этом сервисе является слоем между HTTP-запросами и бизнес-логикой (аналитика + кэш).

5) internal/metrics/metrics.go — определение Prometheus-метрик: go_service_rps_total, go_service_anomaly_total, go_service_anomaly_rate, go_service_cache_hits_total, go_service_cache_misses_total, go_service_request_duration_seconds (гистограмма). Предназначение: в этом сервисе регистрирует и экспортирует метрики для последующего scrape со стороны Prometheus и визуализации в Grafana.

6) internal/simulator/simulator.go — генератор синтетических данных: базовый ряд sin + шум, вставленные аномалии (выбросы) с фиксированным seed, возврат точек и индексов аномалий (ground truth). Предназначение: в этом сервисе используется для тестирования детектора аномалий и расчёта точности (MAPE/recall/FP) без внешних источников данных.

7) k8s/redis.yaml — манифест Redis: Deployment (1 реплика, образ redis:7-alpine, отключена персистентность) и Service ClusterIP на порту 6379. Предназначение: в этом сервисе разворачивает кэш в Kubernetes.

8) k8s/go-service-deployment.yaml — Deployment Go-сервиса: 2 реплики, переменная REDIS_ADDR, ресурсы (requests 50m CPU / 64Mi, limits 300m / 128Mi), readiness/liveness probes, аннотации prometheus.io/scrape/path/port. Предназначение: в этом сервисе описывает, как запускать поды Go-сервиса и как Prometheus должен их скрейпить.

9) k8s/go-service-service.yaml — Service ClusterIP для Go-сервиса (порт 80 → targetPort 8080). Предназначение: в этом сервисе обеспечивает стабильный внутренний адрес для доступа к подам (используется Ingress, port-forward, HPA).

10) k8s/go-service-hpa.yaml — HorizontalPodAutoscaler: min 2, max 5, цель CPU 70% от requests.cpu, autoscaling/v2. Предназначение: в этом сервисе автоматически масштабирует число реплик Go-сервиса при росте нагрузки.

11) k8s/go-service-ingress.yaml — Ingress (NGINX) для хоста go-service.local, путь / → Service go-service:80. Предназначение: в этом сервисе обеспечивает внешний HTTP-доступ к Go-сервису через Ingress-контроллер.

12) k8s/grafana-dashboard-rps-latency.json — JSON дашборда Grafana «Go Service — RPS & Latency»: панели RPS (sum(rate(go_service_rps_total[5m]))), latency p95/avg, total events, pods scraped. Предназначение: в этом сервисе визуализирует нагрузку и задержки.

13) k8s/grafana-dashboard-anomalies.json — JSON дашборда «Go Service — Anomalies»: Anomalies total, Anomaly rate, Anomalies per minute, график over time. Предназначение: в этом сервисе визуализирует детекцию аномалий.

14) k8s/grafana-dashboard-cache.json — JSON дашборда «Go Service — Cache»: hits/misses, hit ratio, rate hits/sec и misses/sec. Предназначение: в этом сервисе визуализирует эффективность кэширования Redis.

