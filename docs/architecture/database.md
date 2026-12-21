# Database boundaries

The implemented identity and workspace relationships are shown in [authentication-erd.mmd](authentication-erd.mmd). Migrations live in backend/database/migrations. The migration runner verifies checksums and runs changes under a PostgreSQL advisory lock.

Customer sessions and staff sessions use separate tables. Staff accounts refer to verified user identities. Staff permissions are assigned per account. Staff invitations store hashed tokens and encrypted MFA secrets. Staff audit records reject updates, deletes and truncation.

Support sessions bind an operator to one workspace and expire after 15 minutes. They expose only workspace name, member count and trial end. Access and termination are audited.

River owns its tables and migrations. The SQLC-only river_projection.sql describes the state column used by the health query. It is never executed as a migration.

Storage, billing and media tables remain future work.

Library folders and collections currently use workspace-scoped containers. Names are unique within each workspace and kind, ignoring case. Changes require an owner, administrator or editor and write an audit entry in the same transaction. Media membership and nested folders remain pending.

Workspace messages use a sender-scoped client ID for safe retries. The latest 100 messages are returned in reverse chronological order. Only current workspace members can read or send messages.

Storage reservations record provider placement, byte size, SHA-256 checksum and expiry. Workspace row locks serialize quota checks. The current limit is the trial allowance, and expired trials cannot reserve more capacity. Reservations do not yet authorize uploads or create media records.
