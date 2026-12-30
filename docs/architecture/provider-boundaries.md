# Provider boundaries

Fenlow runs a modular Go API and a separate River worker from the same module. PostgreSQL is the durable source of truth. Redis handles ephemeral coordination. The web and mobile clients use the OpenAPI contract. Staff access has a separate session and permission boundary.

## Object storage

The storage provider contract covers multipart operations, signed URLs, object reads and deletion, and private derivatives. R2 and B2 currently use the shared S3 protocol adapter. Routing selects the configured primary for new objects and resolves existing objects by their recorded provider and bucket. It does not replicate objects automatically.

Upload commands reserve quota in PostgreSQL before authorizing transfer. Verification checks the original and enqueues processing. Workers retain originals and write separate derivatives. Provider credentials remain on the server.

## Payments

Bachs (bachs.io) is the selected provider. Billing owns prices, entitlements and ledger decisions. The payment adapter owns checkout requests, webhook verification and provider reconciliation. Paid access must follow verified payment events. Sandbox and production provider validation remain release gates.

## Dependencies and risks

- R2 and B2 require independent staging checks for multipart behavior, CORS, signed URLs, checksums and lifecycle cleanup.
- Media processing requires FFmpeg, libvips and ClamAV with bounded worker resources. Large originals may exceed scanner limits.
- Payment settlement, recurring billing, refunds and provider account eligibility require Bachs validation.
- Native transfers, push delivery and platform authentication require device testing.
- Current messaging uses server-managed encryption. MLS work is a prototype and does not provide production E2EE.
- Staff access requires MFA, separate sessions, recent authentication and immutable auditing for sensitive actions.

See [the delivery plan](master-plan.md), [media operations](../operations/media-processing.md), [staff access](../security/staff-access.md) and [conversation encryption](messaging-encryption-decision.md).
