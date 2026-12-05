# Project 01 — High-Throughput Telemetry & Log Ingestion Engine (Pure Go + PostgreSQL)

- **Фаза:** Фаза 2 (Неделя 12)
- **Стек:** Go 1.27, стандартный `net/http` (с таймаутами), Worker Pool + Backpressure `429`, Graceful Shutdown, PostgreSQL 16, `pgx/v5` (`pgxpool` + `CopyFrom` batching), `goose` миграции, `pprof`, `go test -race`, Docker Compose
- **Цель:** Продемонстрировать владение Go Concurrency, управлением памятью/аллокациями, батчингом и аналитическим SQL без тяжелых фреймворков и ORM.
