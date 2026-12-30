# Technology decisions

## Application boundaries

Next.js App Router, React and TypeScript serve the web application. Flutter and Dart serve mobile with native navigation and transfer integration. The staff application uses Tauri and React with a separate authorization boundary. The web design system is the visual reference for all clients.

The Go module contains the API, migration and worker executables. Services own commands and queries. Controllers and routes own HTTP translation and registration. PostgreSQL stores durable state through pgx and SQLC. River runs durable jobs and Redis coordinates ephemeral activity.

## Contracts and storage

The OpenAPI document in `packages/api-contracts/openapi.json` defines client contracts. GitHub generates TypeScript and Dart clients. SQLC reads versioned migrations and query files from `backend/database`. Generated provider-specific code stays separate from handwritten services.

R2 and B2 use a shared S3 adapter behind the storage provider contract. New placement is configured explicitly. Media processing runs in workers with FFmpeg, libvips and ClamAV. Original files and generated derivatives have separate records.

## Delivery phases

1. Identity, workspace membership, permissions and staff access.
2. Storage placement, quota reservations, uploads and verification.
3. Guest deliveries, upload requests and media processing.
4. Messaging, notification delivery and client synchronization.
5. Billing, payment reconciliation and operational controls.
6. Provider staging validation, security review and native device acceptance.

The implementation spans these phases. The [release gates](master-plan.md) and [provider risks](provider-boundaries.md) remain authoritative for production readiness.

## Developer entry points

Use the root Makefile to dispatch GitHub checks, formatting, generation and Android previews. Set `REF` to select a branch. The format and generation workflows can commit changes on feature branches, so review their resulting commits before merging. See [CI operations](../operations-ci.md).
