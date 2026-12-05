# Project 02 (Flagship) — Fintech Order & Payment Ledger Platform

- **Фазы:** Фаза 3 (Ядро W18: HTTP REST + gRPC/Protobuf + `pgxpool` + `goose` + двойная запись + DB `Idempotency-Key` + `SELECT FOR UPDATE` vs optimistic `version` + `testcontainers-go` + `golangci-lint` CI) → Фаза 4 (Флагман W23: Redis Lua Rate Limiter & Cache + Apache Kafka `twmb/franz-go` Transactional Outbox `SKIP LOCKED` + DLQ + JWT RBAC/IDOR + Prometheus/Grafana/`slog`/`pprof` + нагрузочный тест)
- **Цель:** Продакшн-сервис уровня стажировок Авито, Ozon, Яндекса, Т-Банка и VK, запускаемый одной командой `docker compose up --build`.
