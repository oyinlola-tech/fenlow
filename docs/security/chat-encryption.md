# Chat security

Workspace messages use server-side AES-GCM encryption. Authorized clients receive decrypted content over TLS in production. Operators with access to the running service and keys can read messages. This is not end-to-end encryption.

Web and mobile use authenticated WebSockets for conversation updates. Redis distributes ephemeral events, and PostgreSQL remains the source of truth for history and cursors. Clients synchronize history after reconnecting. The gateway checks membership and sessions before forwarding events.

## Key rotation

Without a message key configuration, the legacy key is derived from FENLOW_JOB_KEY. Keep that key available for existing messages. Configure FENLOW_MESSAGE_KEYS as a JSON object mapping key IDs to base64-encoded 32-byte keys from the secrets manager. FENLOW_MESSAGE_ACTIVE_KEY selects the write key. An empty active key reads versioned messages but continues writing the legacy format.

1. Deploy the new reader to every API and worker with the full key map and an empty active key.
2. Set the same active key on every API and worker. Keep all previous keys in the map.
3. After all writers have switched, enable FENLOW_MESSAGE_ROTATE=true on a worker. It re-encrypts older messages in bounded transactions.
4. Confirm no rows use the retired key and account for backups and rollback windows before removing it. Retain the legacy job key for other encrypted data and authentication.

Do not run rotation workers with different active keys. Disable rotation before changing the active key. A failed decryption leaves the batch unchanged and logs an error for investigation. Never put keys in source control or logs.

## End-to-end encryption

The protocol and device lifecycle remain subject to independent review. See the [encryption decision](../architecture/messaging-encryption-decision.md) for the release requirements. No end-to-end encryption is enabled.

Mobile keeps unsent messages in platform secure storage scoped to the current session and conversation. Acknowledgements remove queued entries. Signing out clears that session's queue. The workspace list still requires a network connection when opening the app, so offline access to previously unopened conversations is limited.
