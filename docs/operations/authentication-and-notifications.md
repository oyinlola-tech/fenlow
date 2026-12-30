# Customer authentication and notifications

Customer security settings are available at /account-security. Password login accepts an authenticator code when enabled. Passkeys support fresh verification for sensitive account changes and unfamiliar sign-ins. Public passkey sign-in is not offered. Register a passkey before using it on an unfamiliar device. Changing security settings revokes existing customer sessions.

## Deployment

Set the public web origin to the exact HTTPS origin used by customers. WebAuthn requires a secure context, with localhost permitted for development. The relying party is derived from the configured web origin. Configure the existing encryption key and SMTP settings before enabling accounts. Configure Cloudflare Turnstile with the matching hostname and server-side secret.

For browser push, configure FENLOW_VAPID_PUBLIC_KEY, FENLOW_VAPID_PRIVATE_KEY and FENLOW_VAPID_SUBSCRIBER. Store the private key in the server secrets manager. Customers must explicitly enable browser notifications and grant browser permission. Push and delayed email contain generic notification text rather than message contents.

NOTIFICATION_EMAIL_DELAY controls how long an unread message waits before email delivery. The default is three hours. Delivery requires the background worker and configured SMTP. Muted conversations and notification preferences are respected.

## Native push

Set FENLOW_FCM_PROJECT_ID on the API and worker. Provide Google Application Default Credentials to the worker with permission to send FCM messages. Prefer workload identity over downloaded service-account keys. Configure the Android and iOS apps in the same Firebase project, upload the APNs authentication key to Firebase, and enable Push Notifications for the iOS provisioning profile.

Build Flutter with the public Firebase configuration supplied through dart defines: FENLOW_FIREBASE_API_KEY, FENLOW_FIREBASE_PROJECT_ID, FENLOW_FIREBASE_SENDER_ID, FENLOW_FIREBASE_ANDROID_APP_ID and FENLOW_FIREBASE_IOS_APP_ID. Users opt in from the workspace screen. The worker sends generic notification text and respects notification preferences and conversation muting. Invalid FCM registrations are removed after an unregistered response.

Firebase and APNs credentials, provisioning and real-device delivery require staging validation. Native passkey support remains separate from web WebAuthn. Browser push does not deliver to native apps.

See [Firebase Flutter setup](https://firebase.google.com/docs/cloud-messaging/flutter/get-started) and [FCM HTTP v1 authorization](https://firebase.google.com/docs/cloud-messaging/send/v1-api).
