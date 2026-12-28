# API health and metrics

Use `GET /health` for process liveness and `GET /ready` for PostgreSQL and Redis readiness. Readiness returns 503 when either dependency cannot be reached within two seconds. It does not establish storage, payment, email or worker availability.

Use `GET /ready/worker` to check for a recently heartbeating worker process. A heartbeat expires after 30 seconds. This indicates process presence, and does not establish that queued jobs are progressing. Monitor River backlog and failures separately.

To enable the separate API metrics listener, set `FENLOW_METRICS_ADDRESS` to a private bind address and `FENLOW_METRICS_TOKEN` to a randomly generated secret of at least 32 bytes. Set both or neither. Scrape `/metrics` using an Authorization header with the Bearer scheme. Restrict network access and use TLS at the private proxy when scraping remotely. Do not put the token in URLs or logs.

Metrics include completed classified API requests, status, route templates and duration histograms. WebSocket duration includes connection lifetime. Rejected source requests are recorded in the request audit and are excluded from these counters. Counters reset on process restart. Worker and provider health require separate monitoring.

Worker metrics can be enabled separately with `FENLOW_WORKER_METRICS_ADDRESS` and `FENLOW_WORKER_METRICS_TOKEN`. They expose River job attempt counts and run time by job kind and outcome. River event subscriptions are process-local and may drop events under load. Use the durable River job state for authoritative failure and backlog investigation. Failed attempts are logged without job arguments or error payloads.
