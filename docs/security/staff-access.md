# Staff access

Staff accounts use verified Fenlow identities with a separate staff session store. Customer cookies and workspace roles never grant staff access. The desktop keeps the staff bearer token in memory. Sessions expire after one hour.

The permission registry is seeded in migration 002. Super Admins have the registry permissions. Other staff receive explicit assignments. Only Super Admins can invite staff, change assignments or revoke accounts. Changes require a current password, a fresh non-replayed TOTP code, confirmation and a reason. Self-assignment and revocation of the last Super Admin are prohibited.

Invitations go to an existing verified identity. The recipient enters the emailed token and password in the admin app, enrolls an authenticator and confirms a code. The enrollment secret is encrypted at rest. Security notifications are queued transactionally.

Support access grants workspace metadata for 15 minutes to the requesting operator. The interface displays a banner. Access is attributed and audited. Private media, conversations, customer passwords and payment credentials are excluded.

## Bootstrap

Set FENLOW_STAFF_KEY to a unique base64 encoded 32-byte key, FENLOW_SECURITY_EMAIL to the security contact, and FENLOW_ADMIN_ORIGINS to the exact trusted desktop origins. Keep the staff key separate from the job encryption key.

An authorized operator can run the staff-bootstrap executable in a protected deployment environment after migrations and River setup. Supply FENLOW_BOOTSTRAP_CONFIRM with CREATE_INITIAL_SUPER_ADMIN, FENLOW_BOOTSTRAP_EMAIL with an existing verified account, FENLOW_BOOTSTRAP_TOTP_SECRET with a newly enrolled 20-byte base32 secret, and FENLOW_BOOTSTRAP_TOTP_CODE with its current code. Supply secrets through the deployment secret manager. Remove bootstrap variables after use.

The database rejects updates, deletes and truncation of staff audit events. Production must also restrict the application database role from modifying schema or disabling triggers and retain independent audit backups. Lost MFA requires a documented, independently authorized offline recovery procedure.

## Desktop configuration

Set VITE_FENLOW_API_URL to the trusted HTTPS API endpoint at build time. Configure the exact Tauri webview origins in FENLOW_ADMIN_ORIGINS. Local development may use http://127.0.0.1:1420 and an HTTP loopback API. Production deployments must use TLS.

Staff with support.read can review internal notes during an authorized support session. Staff with support.respond can add notes. Notes are scoped to the workspace and audited. Never include passwords, tokens or payment credentials in notes.
