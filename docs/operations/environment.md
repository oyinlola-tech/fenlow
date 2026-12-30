# Environment and deployment boundaries

The root `.env.example` lists configuration names. Supply real secrets through the deployment secret manager and keep them out of Git. The API and worker require PostgreSQL, Redis and a unique base64-encoded 32-byte `FENLOW_JOB_KEY`. Configure the web URL and API address for the deployment. Use TLS and secure cookies outside local development.

Configure R2 and B2 credentials and private buckets for the chosen placement. Configure the ClamAV socket and media tools on workers. SMTP, Turnstile, push credentials, staff access settings, message encryption keys and Bachs credentials require separate provisioning.

Run migrations before starting the API and workers against a new database. Check health and worker metrics, then verify the provider integrations in staging. Never use production secrets in CI or treat a successful build as proof of provider delivery.

Use [GitHub Actions](../operations-ci.md) for generation, formatting, tests and builds. The standalone Android APK workflow produces a debug artifact for frontend review. A physical device needs a reachable API URL for connected features.
