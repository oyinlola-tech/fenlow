# Chat security

Workspace messages use authenticated server-side AES-GCM encryption at rest. The API derives a separate message key from the configured job key using HMAC-SHA256. Keep this key stable and backed up in the secrets manager. Rotating it requires a versioned re-encryption migration.

The API decrypts messages for authorized members. This is not end-to-end encryption. The server and anyone with the key can read chats. TLS is required for transport. Existing messages written before the encryption migration remain plaintext until migrated.

Web clients receive updates over authenticated server-sent events. Redis notifications accelerate delivery, while periodic database reconciliation recovers missed notifications. Connections recheck membership and reconnect when the HTTP timeout expires. Mobile currently refreshes every three seconds.

True end-to-end encryption requires a separate design for device identity, verification, group membership changes, key recovery and multi-device history. No such guarantee is provided by this implementation.
