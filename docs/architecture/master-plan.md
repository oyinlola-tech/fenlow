# Fenlow architecture

The web and mobile apps serve customers. Fenlow Admin is a separate Tauri desktop app for internal staff. All three use the Go API and shared contracts. Staff authorization uses a distinct session store and permission registry.

## Responsibilities

Services own commands, queries and authorization. Controllers translate HTTP. Repositories own persistence. PostgreSQL stores durable state and River jobs. Redis handles rate limiting and temporary coordination. Storage and payment providers remain behind adapters.

## Phases

1. Establish repository rules, shared design tokens and GitHub quality gates.
2. Implement staff MFA, restricted sessions, permission assignment and immutable auditing.
3. Add the desktop operations experience and authorized customer search.
4. Add purpose-limited, expiring support access with visible attribution and revocation.
5. Connect verified platform metrics, provider health, billing and incident operations.
6. Complete media transfers, guest delivery, upload requests and mobile navigation.
7. Verify provider sandboxes, recovery procedures and release security.

## Dependencies and risks

Tauri builds require native platform dependencies and signing for distribution. Staff provisioning requires a verified identity, a secure MFA enrollment process and a security notification destination. Provider health and revenue must remain unavailable until backed by real integrations. Support access must never expose passwords, tokens, private media or conversations by default.
