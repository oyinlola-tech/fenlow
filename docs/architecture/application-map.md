# Application map

## Web

| Area | Routes | Responsibility |
| --- | --- | --- |
| Public | `/`, `/product`, `/product/[slug]`, `/solutions`, `/solutions/[slug]` | Explain the media workflows using the existing Afterimage composition |
| Authentication | `/login`, `/register`, `/forgot-password`, `/reset-password`, `/verify-email`, `/resend-verification` | Customer identity and recovery |
| Workspace | `/workspace`, `/console` | Workspace shell and representative console |
| Invitations | `/accept-invitation` | Accept a scoped membership invitation |
| Account | `/account-security` | Customer security settings |
| Guest access | `/share/[token]`, `/upload/[token]` | Account-free scoped delivery and upload |
| Recovery | `/redirect`, `/error/[code]` | Redirect and error handling |

## Other clients

Flutter owns native navigation, media selection and transfers while using the same API and shared design tokens. The Tauri staff application uses separate staff authentication and operations navigation. Customer credentials do not confer staff access.

## Review

Use [the web design reference](../design/web.md) for typography, tokens and responsive review. The web and mobile screenshot artifacts in GitHub Actions cover representative screens. Review light, dark and system states before accepting visual changes.
