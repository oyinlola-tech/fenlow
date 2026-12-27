# Request source and authentication

The Go request audit middleware classifies requests using the supported source enum. A source header is a claim. Browser origins are checked against the configured origin, while protected native authentication requires verified, request-bound native integrity or an authenticated attestation. Staff sessions use a separate authorization boundary and MFA.

Web authentication validates Turnstile on the server with the expected action and hostname. Tokens are single-use. Native clients use App Attest or Play Integrity where configured. Successful native sign-in returns a bearer token for secure device storage. Browser sign-in uses an HTTP-only cookie.

Request IDs are assigned by the server. Audit records contain route patterns, timing, outcomes and bounded metadata. IP addresses and installation identifiers are keyed fingerprints. Workspace attribution requires a current membership lookup. Staff need the request-read permission to inspect records and an additional permission to search identifiers.

Production requires configured Turnstile credentials, permitted origins, trusted proxies and native integrity credentials. Native integrity and external service behavior require provider and device validation.
