# Fenlow architecture

Fenlow exchanges original creative media through private workspaces and account-free guest links.

## Repository

The web application lives in `apps/web`. The Go module lives in `backend`. The Flutter application lives in `apps/mobile` and shares the generated OpenAPI client. TypeScript packages use pnpm and Turbo. Go and Flutter retain their own toolchains.

## Runtime

```mermaid
flowchart TD
  W[Next.js web] --> A[Go API]
  M[Flutter mobile] --> A
  A --> P[(PostgreSQL)]
  A --> R[(Redis)]
  A --> S[Storage placement]
  S --> R2[Cloudflare R2]
  S --> B2[Backblaze B2]
  A --> B[Billing]
  B --> Pay[Bachs adapter]
  P --> J[Go River worker]
  J --> F[FFmpeg and libvips]
  J --> E[Email and notifications]
```

The API and worker share a Go module. Services own commands and queries. Controllers translate HTTP, repositories execute sqlc queries through pgx, and provider adapters contain external protocols. River jobs can be enqueued in the same transaction as domain changes. Redis is reserved for rate limits and ephemeral coordination.

## Data and safety

Every workspace resource has a workspace ID. Authorization derives membership from the authenticated session. Guest tokens grant access to specific resources only. Storage reservations and billing exposure are locked transactionally before signing upload instructions. Original and derived objects have separate records. Payment events require signature verification and idempotent reconciliation. Bachs is the selected payment adapter, subject to sandbox validation.

## Delivery phases

1. Identity, sessions, workspace ownership, invitations, roles and audit.
2. R2 and B2 adapters, storage routing, reservations, direct multipart transfers and verification.
3. Private guest deliveries, previews, downloads and revocation.
4. Scoped guest upload requests and resumability.
5. Workspace messaging and notifications.
6. Metering, trial limits, fixed quotas, spending caps, wallet and Bachs payments.
7. Operational controls, release hardening and end-to-end validation.

Flutter shares the OpenAPI contract with web. Native transfer support and device tests are required before claiming background transfer reliability.

## Risks

Provider differences in multipart limits and checksums require integration tests against both services. A signed URL remains usable until expiry. Financial caps must include accrued usage and projected exposure from active reservations. Payment capabilities and account eligibility must be verified in the Bachs sandbox and production onboarding. Retention periods and trial eligibility need explicit operational configuration.

See the [technology decisions](technology.md), [application map](application-map.md), [provider boundaries](provider-boundaries.md) and [environment guide](../operations/environment.md).

See [the updated architecture plan](master-plan.md) and [staff access](../security/staff-access.md).

## Library organization

Media listing uses a workspace-scoped cursor ordered by creation time and ID. Web and mobile libraries load additional pages without losing older originals. Delivery and attachment pickers also support loading more media.

The library API manages workspace-scoped folders and collections. Members can list them, while owners, administrators and editors can create, rename and delete them. Upload verification, media derivatives, archives and scoped guest delivery use separate services. The storage reconciliation worker checks completed objects against their recorded provider size.

## Messaging

The web workspace connects to an authenticated conversation WebSocket gateway. Membership is checked on connection and during message handling. PostgreSQL stores messages, sequence numbers, cursors and transactional outbox events. A worker publishes events to Redis for connected gateways. Clients synchronize history after reconnecting. Typing and presence use ephemeral events.

Web and mobile messaging use the conversation API and realtime connections. Message mutations, reactions, attachments and durable notification records are handled by the messaging services. The notification worker supports configured browser push and delayed email delivery. Message bodies use server-managed encryption. End-to-end encryption and independent security review remain pending. See [the encryption decision](messaging-encryption-decision.md) and the [realtime flow](realtime-messaging.mmd).

## Native media transfers

The Flutter library supports file selection and native photo and video selection. Android picker recovery asks for confirmation before uploading a recovered selection to its original workspace. Downloads use native background tasks with pause, resume and cancellation, and active download handles are canceled on sign-out. Uploads resume from verified multipart progress after selecting the same original again. Native operating systems may suspend transfers, and device testing is required to establish behavior after termination.

JPEG, PNG, GIF, WebP, HEIC and MP4/QuickTime originals are accepted after server-side signature and checksum checks. HEIC previews require a libvips installation with HEIF decoding support. QuickTime previews use the same isolated FFmpeg worker path as MP4. File signatures alone do not establish that a media container is valid.

Completed mobile downloads can be exported through the native share sheet. The user chooses the destination explicitly. If a previously downloaded file has been removed, the library requests a fresh authorized download.
