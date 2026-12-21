# Signup protection and promotional trials

Every account registration through the public API requires a Cloudflare Turnstile token. The web widget uses the signup action. The API validates the token with Siteverify, checks the action and configured hostname, and records a token digest to reject replay. Network failures reject signup. Mobile users create accounts on the website and can sign in on mobile afterward.

## Configuration

Set TURNSTILE_SECRET and TURNSTILE_HOSTNAME on the API. Configure a Managed widget in Cloudflare for the web hostname. Set NEXT_PUBLIC_TURNSTILE_SITE_KEY when building the web app. Keep the secret in the server secret manager. Use separate widgets and hostnames for each environment.

SIGNUP_ATTEMPTS_PER_MINUTE controls the temporary per-IP registration limit. SIGNUP_FAILURE_LIMIT, SIGNUP_FAILURE_WINDOW and SIGNUP_COOLDOWN control the temporary cooldown for repeated invalid challenges. Provider outages do not count as failed challenges. Repeated failed logins also require a separately verified login-action Turnstile challenge. LOGIN_CHALLENGE_FAILURE_LIMIT controls that threshold. Repeated invalid email-verification tokens trigger a separate temporary cooldown controlled by VERIFICATION_FAILURE_LIMIT, using the configured failure window and cooldown duration. Mobile sign-in may need to wait for the temporary challenge window to expire because the native app does not render Turnstile. Rate limiting uses the connection address by default. Behind a reverse proxy, set FENLOW_TRUSTED_PROXY_CIDRS to the comma-separated CIDRs of your actual ingress proxies. Only trusted peers can supply X-Forwarded-For. Ensure your ingress appends the verified client address and prevents direct public access to the API.

SIGNUP_DISPOSABLE_DOMAINS_FILE points to a newline-delimited domain policy file mounted on the API. The GitHub workflow “Refresh signup domain policy” produces an artifact from the maintained disposable-email-domains list. Review and deploy the artifact to the API, then restart it to load updates. The API requires a nonempty file by default. Set SIGNUP_DISPOSABLE_POLICY=allow to explicitly disable blocking. Domain checks do not prove mailbox ownership. Verification remains mandatory. DNS/MX lookups are omitted because transient DNS errors can reject valid addresses.

## Campaign lifecycle

Staff with trials.read can view campaigns. Staff with trials.manage can create or close campaigns and disqualify awards using a fresh password, MFA code, confirmation and reason. Read access also requires a staff session. Grant both permissions to staff who need the management screen.

The worker closes due campaigns and takes a snapshot of users created and verified during the campaign window with successful signup protection. It shuffles candidates using the operating system cryptographic random source and records their ranks. A transaction locks the campaign, selects up to five users and records the algorithm and timestamp. Repeated worker runs leave closed campaigns unchanged. A separate transaction activates selected entitlements and retries after failures.

Disqualification preserves the original award and selects the next eligible unawarded candidate from the frozen random order. No new candidates enter a closed campaign. Empty slots remain unfilled when the snapshot is exhausted. Early closure changes the campaign deadline and is recorded in the staff audit log.

A trial lasts one calendar month from activation and binds to the owner's workspace. New workspaces do not automatically receive trials. Existing workspaces retain their previous expiry. The existing trial storage and membership limits apply. Existing email uniqueness and rate limits prevent exact duplicate registrations. Similar addresses generate advisory review signals. Staff can exclude a confirmed ineligible account with MFA and a reason, or restore eligibility. Signals alone never exclude anyone. The draw records an eligibility result and reason for every account in the campaign window. Different verified addresses cannot reliably establish a shared identity. Staff must investigate abuse before disqualifying an award.

## Validation and deployment

Run migrations before starting the API and worker. GitHub Actions generates clients, runs Go and integration tests, checks formatting and builds the applications. The web job includes Chromium screenshots for light and dark signup at mobile and desktop widths. Browser checks use a simulated widget and API response. They do not validate Cloudflare credentials.

Confirm a real signup with the configured Cloudflare widget, email delivery and the deployed worker before enabling a campaign. Production needs TLS, a configured SMTP provider, Redis, PostgreSQL and staff credentials. Retain security records according to the deployment's privacy and retention policy. The worker removes expired challenge digests and password reset tokens. Verification email queueing and SMTP acceptance are recorded separately. SMTP acceptance does not guarantee inbox delivery. A crash between SMTP acceptance and audit persistence can cause a retry to send a duplicate email. Password resets revoke customer and staff sessions.
