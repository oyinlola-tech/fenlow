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

## Proposed client protocol

Use MLS (RFC 9420) for both direct and group conversations in the prototype. Evaluate OpenMLS as the shared Rust implementation, compiled to WebAssembly for the browser and exposed through a native binding for Flutter. This selection is provisional until the integration and independent review pass. OpenMLS documents native and WebAssembly targets, but Fenlow must supply and review its own bindings and storage. Signal's libsignal is AGPLv3 and its maintainers explicitly do not support external use.

## Identity and enrollment

Each installation generates its own MLS credential and signing key locally using the library. Store private state in platform-protected storage, with authenticated encryption for the persisted MLS database. Browser storage needs a separate threat assessment because script execution in the origin can access active keys.

The server authenticates the account and publishes public device credentials and one-use key packages. A trusted device approves a new device after comparing its credential fingerprint through an authenticated channel. Show unverified devices explicitly. Account authentication alone does not establish a trusted device identity. Bind approval to the user and device identifiers and reject revoked credentials.

## Membership and delivery

Represent each device as an MLS member. The delivery service stores opaque proposals, commits, welcomes and application messages with unique identifiers and an ordered conversation cursor. Enforce workspace and conversation authorization for every operation. Never accept a client-provided membership claim as authorization.

Serialize accepted commits against the current epoch. Reject stale commits and require the client to rebase on the accepted state. Deliver a welcome only to its intended device. Removing a member or device requires a committed epoch change before accepting messages for the new membership. Block sending while a required removal is pending. New devices receive future messages only unless a trusted device explicitly transfers history.

## Recovery and attachments

Persist MLS state atomically before acknowledging a processed message. Retain only the past epochs required by the documented offline window. Detect replay and duplicate delivery using protocol processing and durable event identifiers. If state is lost, enroll a new device through a trusted device. Losing every trusted device can make old messages unrecoverable. Do not give the server recovery keys.

Encrypt attachment bytes on the sender's device using a reviewed authenticated encryption library and a fresh key. Deliver the key and integrity metadata inside the MLS application message. Authorize object downloads independently of knowledge of the object key. Do not expose plaintext thumbnails or attachment keys to the server for protected conversations.

## Product and rollout

Keep plaintext search on the client. Reports require explicit selection and consent. Push and email contain generic text. Preserve existing server-encrypted conversations as a separately labeled mode; do not silently downgrade a protected conversation or migrate plaintext history into a new group.

The prototype must demonstrate browser-to-Android and browser-to-iOS interoperability, simultaneous commits, replay rejection, device removal, offline catch-up and loss of local state. Test with fixed protocol vectors and a real relay. Release requires independent review of identity binding, storage, membership transitions, metadata exposure and recovery. The current product has no MLS transport or client E2EE enabled.

## References

- [RFC 9420](https://www.rfc-editor.org/rfc/rfc9420.html)
- [RFC 9750](https://www.rfc-editor.org/rfc/rfc9750.html)
- [OpenMLS platform guidance](https://book.openmls.tech/user_manual/wasm.html)
- [OpenMLS state persistence](https://book.openmls.tech/user_manual/persistence.html)
- [libsignal support and license](https://github.com/signalapp/libsignal)

## Delivery schema

Migration 034 introduces storage for device credentials, expiring one-use key packages, group epochs and opaque events with explicit recipients. No public endpoint enables this schema yet. Device approval, package validation and consumption, epoch serialization, recipient authorization and client bindings must be implemented and reviewed before enabling it. The schema alone provides no E2EE guarantee.

## Client prototype state

The shared Rust prototype exposes serialized key packages, welcomes, commits and application messages, with a WebAssembly interface. It can export and restore an authenticated AES-256-GCM state snapshot using a caller-supplied storage key. The snapshot includes private MLS state and must remain confidential. The caller must provision the key through platform-protected storage and persist the latest snapshot atomically with message processing and outbound delivery state.

Snapshot authentication does not prevent rollback or cloning. Restoring an older snapshot or using the same device state concurrently can compromise protocol security. Production integration must enforce single-writer ownership, rollback detection and crash recovery, and must establish a new verified device when state cannot be trusted. Browser key storage and XSS exposure require a separate review. The prototype is not wired into the customer messaging UI or enabled for production conversations.
