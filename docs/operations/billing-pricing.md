# Starter pricing

Starter pricing is stored in `billing_prices` as minor currency units per decimal GB (1,000,000,000 bytes). The initial USD rate is 100 cents per GB. The NGN rate remains unset until an authorized billing administrator configures it.

The workspace owner selects a billing country before checkout. Nigeria maps to NGN and other supported countries map to USD. The first checkout locks the workspace currency. A country is self-declared and is not proof of nationality or residence. Changing an incorrectly selected country requires an operational database correction after reviewing pending payments.

The admin desktop's Starter pricing page requires billing permissions. Changes require a staff password, fresh MFA, a reason and confirmation, and produce an immutable staff audit event. New agreements use the updated rate. Existing agreements retain their recorded rate and cap.

Fixed capacity prices and prepaid caps are calculated from configured byte limits and the selected rate. Bachs credentials and webhook configuration are required to accept payments. Verify provider currency support and settlement in the sandbox before enabling production checkout.

Sensitive checkout verification is scoped to the current session and UTC day. Enrolled users verify with their passkey. Other users verify their password and, when enabled, their authenticator code. Credential changes still require fresh verification.

## Checkout reconciliation

When Bachs is configured, the River worker periodically looks up pending checkout sessions with recorded provider IDs. A paid session passes through the same amount, currency, workspace and idempotency checks as a signed webhook. Open sessions and lookup failures are retried with a longer delay after repeated checks. Expired or cancelled sessions stop being checked. The worker never treats a browser redirect as proof of payment.

A checkout creation whose response was lost before its provider ID was recorded still requires operator reconciliation. Verify the provider's records before creating a replacement payment. Live Bachs behavior and fees require sandbox and deployment validation.

## Recurring fixed capacity

Set `BACHS_FIXED_USD_PRODUCT` to the ID of an active monthly USD Bachs product with no trial. The product price must exactly match the current fixed-capacity price calculated from the configured capacity and USD rate. A mismatch prevents checkout. Create a replacement product when the price changes. Existing subscribers retain their agreed product and price.

Owners explicitly choose monthly auto-renewal and can manage or cancel through the short-lived Bachs customer portal. Configure the portal and subscription webhooks for the same Bachs account. The server verifies signed subscription events and serializes updates with workspace billing operations. Provider-managed subscriptions currently support USD cards only. NGN and prepaid usage remain manual payments. Bachs handles renewal retries according to its account settings.

A pending checkout can be resumed or replaced after Bachs confirms it ended. If a provider request succeeded but its response was lost, the same intent is retried with the same idempotency key. Production rollout requires sandbox verification of checkout, renewal, cancellation, webhook delivery and portal behavior.

## Bachs sandbox checkout check

The manually triggered Bachs checkout sandbox workflow requires a protected `bachs-sandbox` GitHub environment. Configure `SANDBOX_BACHS_API_KEY`, `SANDBOX_BACHS_WEBHOOK_SECRET`, `SANDBOX_BACHS_EMAIL` and `SANDBOX_BACHS_SUCCESS_URL` as environment secrets. Use a sandbox key with payment read and write permissions, a controlled email address and a public HTTPS return URL.

Enter `SANDBOX` to create an unpaid sandbox checkout, repeat its idempotent request and read its status. The check rejects live keys. It does not complete a payment or verify webhook delivery, subscription renewal, cancellation or settlement. Exercise those separately with the provider's sandbox and signed webhook endpoint before release.

## Storage warnings

Verified storage usage records warnings at 80%, 95% and 100% of the workspace limit. Each threshold is recorded once per UTC billing month in the same transaction as usage processing. The owner sees the highest recorded threshold in the billing overview. The record describes usage at the time of crossing and may differ from the current limit after a plan change. The owner sees the warning in the web billing view and API response. The notification worker queues an email for the highest pending threshold per month to the verified owner when email notifications are enabled. Email delivery depends on the configured SMTP worker. The worker also sends generic storage warnings to the verified owner’s opted-in browser and native push destinations when the corresponding provider is configured. Each threshold and destination is tracked separately, and failed sends are retried. Provider acceptance does not prove device receipt.

The mobile workspace menu also exposes the owner-only billing and storage overview, including recorded warnings and invoices. Checkout and subscription management remain available in the web application.

## Optional upload limits

Workspace owners can set monthly file and byte ceilings after sensitive-session verification. Limits count accepted upload reservations, including guest reservations and canceled or failed attempts, within the UTC calendar month. Resuming a reservation does not count again. Changes and new reservations serialize on the workspace row. Existing files remain accessible when a limit is reached.
