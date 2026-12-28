# API health and metrics

Use `GET /health` for process liveness and `GET /ready` for PostgreSQL and Redis readiness. Readiness returns 503 when either dependency cannot be reached within two seconds. It does not establish storage, payment, email or worker availability.

To enable the separate API metrics listener, set `FENLOW_METRICS_ADDRESS` to a private bind address and `FENLOW_METRICS_TOKEN` to a randomly generated secret of at least 32 bytes. Set both or neither. Scrape `/metrics` using an Authorization header with the Bearer scheme. Restrict network access and use TLS at the private proxy when scraping remotely. Do not put the token in URLs or logs.

Metrics include completed classified API requests, status, route templates and duration histograms. WebSocket duration includes connection lifetime. Rejected source requests are recorded in the request audit and are excluded from these counters. Counters reset on process restart. Worker and provider health require separate monitoring.
