# Request source security

## Trust boundaries

Every application API request supplies a supported source, application version and platform. The server assigns a request ID and returns it in `X-Fenlow-Request-ID`. The server also accepts an optional installation identifier and stores only a keyed fingerprint. Source, version and installation are claims and never establish user identity. Customer sessions, workspace authorization and separate staff sessions and MFA remain mandatory.

The browser WebSocket API cannot set arbitrary headers. Browser sockets use the validated Origin and non-secret version and platform query parameters. Native sockets send headers. The signed Bachs webhook and health endpoint are outside application-source classification. The webhook retains its provider signature validation.

Web signup, login, password recovery and verification use distinct Cloudflare Turnstile actions. The API checks Siteverify success, action and configured hostname, and rejects replayed tokens. Each login attempt requires a fresh challenge. A passkey login completion consumes the short-lived server challenge issued after the password and any required MFA have been checked. Staff login uses its separate MFA boundary.

## Native authentication

Native authentication requires independently verified evidence. Android can use Google Play Integrity classic requests. iOS uses Apple App Attest. Desktop can use a short-lived, single-use Ed25519 assertion issued by a trusted attestation broker. The API does not accept a source header, installation ID or embedded app secret as proof.

The broker must independently verify the platform's attestation, including app identity, freshness and request binding. It must not issue assertions based solely on client claims. Its signed compact JWS contains:

| Claim | Value |
| --- | --- |
| `iss` | Configured broker issuer |
| `aud` | `fenlow-api` |
| `source` | `mobile` or `desktop` |
| `htm` | HTTP method |
| `htu` | Exact API path |
| `body_sha256` | Lowercase SHA-256 hex of the exact request bytes |
| `iat`, `exp` | Unix seconds, maximum lifetime 120 seconds |
| `jti` | Unique assertion identifier |

The broker client sends its assertion in `X-Fenlow-Attestation`. Redis prevents reuse. Desktop broker enrollment remains deployment work. Do not enable native authentication by signing arbitrary client data.

## Android Play Integrity

Link the Android application to its Google Cloud project in Play Console and enable the Play Integrity API. Set `FENLOW_ANDROID_PACKAGE` to the published application ID and `FENLOW_ANDROID_CERTIFICATES` to a comma-separated list of allowed URL-safe base64 SHA-256 signing certificate digests. Configure Google Application Default Credentials with permission to decode integrity tokens. Keep credentials in the deployment secret manager.

Flutter requests a Play Integrity token bound to the HTTP method, path and exact request body through a random nonce. The API decodes it through Google, checks package, signing certificate, recognition, device integrity and freshness, and rejects nonce reuse through Redis. Requests fail closed if verification is unavailable. Play-recognized release distribution and a real device are required for acceptance. Debug builds signed with a different certificate will not pass the production policy.

Reference the [Play Integrity classic request guide](https://developer.android.com/google/play/integrity/classic) and [verdict documentation](https://developer.android.com/google/play/integrity/verdicts) for setup and policy details.

Android release builds require `FENLOW_ANDROID_KEYSTORE`, `FENLOW_ANDROID_KEYSTORE_PASSWORD`, `FENLOW_ANDROID_KEY_ALIAS` and `FENLOW_ANDROID_KEY_PASSWORD`. Supply these through the release environment. The Play app signing certificate, rather than the upload certificate, belongs in the API allowlist.

## Apple App Attest

Set `FENLOW_IOS_APP_ID` to the Apple team identifier and bundle identifier separated by a period, for example `TEAMID1234.io.fenlow.fenlowMobile`. Enable App Attest for the app identifier and use a matching provisioning profile. Apply migration 031 before enabling the API configuration.

The API verifies the attestation against Apple's bundled App Attestation root, requires the production environment and stores the public key and receipt. Each protected request uses a single-use Redis challenge and a request-bound assertion. The database advances the sign counter with a compare-and-set operation to reject replays. Concurrent assertions arriving out of order can require a retry.

Debug builds request the development environment. The production verifier rejects development attestations. Validate the production flow with a signed distribution build on a supported physical device. Simulators and unsupported devices fail closed. The receipt is retained for future Apple fraud-risk assessment, which is not currently implemented.

The verifier uses [Apple's validation procedure](https://developer.apple.com/documentation/devicecheck/validating-apps-that-connect-to-your-server) and the [Go App Attest library](https://github.com/takimoto3/app-attest). Independently review the integration and validate enrollment, tampering and replay on a real device before release.

## Configuration

Set `TURNSTILE_SECRET`, `TURNSTILE_HOSTNAME` and the web application's `NEXT_PUBLIC_TURNSTILE_SITE_KEY` for the intended environment. Configure the widget in Managed mode. Never put the secret in a client build.

Set `FENLOW_ATTESTATION_ISSUER` and `FENLOW_ATTESTATION_PUBLIC_KEY` to the broker issuer and base64-encoded raw Ed25519 public key once the broker is deployed. Rotate keys through a coordinated deployment. Set `FENLOW_SERVICE_IDENTITY` to the expected certificate URI SAN for internal requests. The API must receive a verified client certificate directly for this path; forwarded certificate headers are not trusted. Configure TLS client certificate verification at the API listener before enabling internal service traffic.

`FENLOW_TRUSTED_PROXY_CIDRS` is a comma-separated list of trusted proxy networks. Forwarded addresses are ignored for untrusted peers. `FENLOW_ACCEPTED_CLIENT_VERSIONS` optionally restricts accepted versions. `FENLOW_AUTH_ATTEMPTS_PER_MINUTE` controls the pre-challenge IP rate limit. Configure proxy ranges and rate limits for the deployment.

## Audit and privacy

The API persists request start records before handling requests and returns an unavailable response if that write fails. Completion records include the route pattern, status, elapsed time, security decision, challenge outcome and reason, hostname validation, rate-limit and abuse results. Successful sign-ins record the authenticated actor; pending MFA and passkey challenges are distinguished from completed sign-ins. Browser origins and supplied referrers are checked against the appropriate customer or staff origin list. A failed completion write is logged with the request ID. Workspace IDs in audit records describe the requested workspace after session authentication, and do not by themselves prove authorization.

The admin Request security view requires `security.requests.read`. Searching by IP or installation identifier additionally requires `security.requests.identifiers`. Search values are sent in a request body and compared to keyed fingerprints. No credentials or challenge tokens are recorded. Staff permission assignment remains subject to the existing staff authorization controls.

The worker deletes expired request records in bounded batches. Configure `FENLOW_REQUEST_AUDIT_RETENTION` as a Go duration of at least 24 hours. The default is 720 hours. Set retention and key management according to the platform privacy policy. Monitor audit write failures and cleanup backlog.

Native sign-in and passkey completion return bearer tokens only after a successful native integrity decision. Browser sessions retain HTTP-only cookies. Workspace attribution in request records requires a membership lookup for the authenticated actor.
