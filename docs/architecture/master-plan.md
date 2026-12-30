# Fenlow delivery plan

## Implemented foundations

The web, Flutter and staff desktop applications share the Go API and OpenAPI contracts. The backend is a modular monolith with separate API, migration and worker executables. PostgreSQL holds durable state, River schedules jobs, and Redis supports ephemeral coordination. The staff desktop uses a separate authorization boundary.

Workspace membership controls access to media, conversations and billing. Uploads reserve quota before issuing provider instructions. Verification checks the original content before publishing media. R2 is the default placement and B2 is available through the storage adapter. Guest links grant scoped access. Provider size reconciliation records discrepancies for investigation.

Messaging uses authenticated realtime connections, durable history and an outbox. Message encryption is server-managed. The current design does not provide end-to-end encryption.

## Release gates

- Validate R2 and B2 multipart, CORS, checksums, lifecycle rules and recovery against real sandbox buckets.
- Validate Bachs checkout, signatures, settlement, refunds and account eligibility against the provider contract and sandbox. Keep paid access tied to verified payment events.
- Verify native background transfers on iOS and Android and configure push delivery for each platform.
- Validate staff MFA, recent authentication, explicit reasons and immutable audits for sensitive actions.
- Review source classification, trusted proxy handling and Turnstile enforcement against forged client claims.
- Complete an independent review and cross-platform interoperability testing before enabling end-to-end encryption.
- Review light, dark and system screenshots against the web design reference and exercise responsive layouts.

Run checks, generation, builds and tests in GitHub Actions. Provider sandbox and device validation remain separate release activities.
