# Conversation encryption decision

## Current boundary

The backend encrypts message bodies before database storage using AES-GCM and a derived application key. Authorized history and realtime delivery decrypt on the server. Operators with access to the running service and its key can read messages. This is not end-to-end encryption. Production requires TLS, protected key provisioning, encrypted backups and key rotation procedures. Versioned message keys and a background re-encryption worker support rotation. Follow the [rotation procedure](../security/chat-encryption.md).

## Protocol evaluation

MLS, specified by RFC 9420, supports asynchronous group key agreement. OpenMLS is a Rust implementation with a published independent audit. Signal's libsignal exposes Java, Swift and TypeScript interfaces for Signal clients, with native distribution considerations. OpenMLS documents WebAssembly support and native Rust targets. Fenlow still needs to validate its own browser and Flutter bindings, secure persistence and interoperability. Signal explicitly does not support external use of libsignal and licenses it under AGPLv3.

Evaluate OpenMLS for group and direct conversations using a shared client implementation, and evaluate libsignal for direct messaging if its licensing and deployment constraints fit. Final selection is pending a cross-platform prototype, dependency review and independent assessment. The Go backend should relay opaque protocol messages and manage authorized delivery, without holding client private keys.

## Release requirements

Each device needs a locally generated identity protected by platform storage. Enrollment must be approved by a trusted device or an explicitly verified recovery process. Publish authenticated key packages and verify identities before adding devices. Group changes must advance the protocol epoch and exclude removed devices from future keys. Rotate and revoke device credentials using the selected protocol's procedures.

Encrypt attachments on the sending device and distribute their keys through the encrypted conversation. Use client-side search for protected content. Push notifications contain no message body by default. Recovery requires a trusted device or an explicitly protected recovery mechanism. Losing all trusted devices can make old messages unrecoverable. Backups must be opt-in and encrypted with keys unavailable to the server. Support reports may include only content deliberately selected by a participant.

Before release, validate browser and Flutter interoperability, device changes, group removal, replay handling, recovery, offline synchronization and attachment access. Obtain independent security review. No E2EE implementation is currently enabled.

## References

- [MLS protocol](https://www.rfc-editor.org/rfc/rfc9420.html)
- [MLS architecture](https://www.rfc-editor.org/rfc/rfc9750.html)
- [OpenMLS](https://github.com/openmls/openmls)
- [OpenMLS WebAssembly guidance](https://book.openmls.tech/user_manual/wasm.html)
- [OpenMLS persistence requirements](https://book.openmls.tech/user_manual/persistence.html)
- [OpenMLS audit](https://blog.phoenixrd.com/openmls-independent-security-audit/)
- [Signal libsignal](https://github.com/signalapp/libsignal)

## Notifications

In-app notifications contain identifiers and timestamps, not message bodies. The outbox publishes user-scoped notification events after message persistence. The gateway rechecks session and conversation access before forwarding. Clients reload the durable inbox on reconnect. The worker supports delayed email and browser push when configured. Native push delivery uses FCM when configured and requires real-device validation.
