# Customer authentication and notifications

Customer security settings are available at /account-security. Password login accepts an authenticator code when enabled. Passkeys support sign-in and fresh verification for sensitive account changes. Register a passkey before using it on an unfamiliar device. Changing security settings revokes existing customer sessions.

## Deployment

Set the public web origin to the exact HTTPS origin used by customers. WebAuthn requires a secure context, with localhost permitted for development. The relying party is derived from the configured web origin. Configure the existing encryption key and SMTP settings before enabling accounts. Configure Cloudflare Turnstile with the matching hostname and server-side secret.

For browser push, configure FENLOW_VAPID_PUBLIC_KEY, FENLOW_VAPID_PRIVATE_KEY and FENLOW_VAPID_SUBSCRIBER. Store the private key in the server secrets manager. Customers must explicitly enable browser notifications and grant browser permission. Push and delayed email contain generic notification text rather than message contents.

NOTIFICATION_EMAIL_DELAY controls how long an unread message waits before email delivery. The default is three hours. Delivery requires the background worker and configured SMTP. Muted conversations and notification preferences are respected.

Native mobile passkeys and native APNs/FCM delivery require additional platform integration and configuration. Browser push does not deliver to native apps. Verify the complete flows in hosted CI and a configured staging environment before production use.
