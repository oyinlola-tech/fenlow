# Storage operations

Configure private R2 and B2 buckets with the variables in `.env.example`. The default placement is R2. Set `FENLOW_STORAGE_PLACEMENT=b2` to place new uploads on a configured B2 bucket. Existing objects retain their recorded provider and bucket. Keep old provider credentials available until those objects have been migrated.

Configure bucket CORS for the deployed web origin, PUT and GET, and the headers used by browser uploads. Restrict application keys to the required private buckets. Keep public bucket access disabled.

Uploads reserve quota before issuing short-lived multipart URLs. The worker streams completed objects to verify their SHA-256, size and detected media type before publishing them to the workspace. Only JPEG, PNG, GIF, WebP and MP4 are currently accepted. The worker aborts expired or canceled multipart sessions and removes failed objects. Configure a provider lifecycle rule to abort abandoned multipart uploads in case a process stops between provider creation and database persistence.

Guest upload requests have independent file and byte limits. Their creator must retain workspace management access. The creator is recorded as the sponsor for quota and audit attribution. Guest links expose no workspace membership or other files.

Delivery links can be revoked for new requests. Previously issued signed URLs remain valid until their expiry. Provider access, CORS and multipart behavior require verification against both providers in a dedicated sandbox.

The reconciliation worker periodically checks completed reservations against the recorded provider and bucket using HEAD. It stores the latest outcome and observed size in `storage_reconciliation_checks`. Matched objects are checked again after 24 hours. Unavailable checks are retried after 15 minutes. A missing object or size mismatch produces a warning with the reservation and workspace IDs.

Investigate discrepancies against the provider and upload audit records before taking corrective action. Reconciliation never deletes objects or changes quota. HEAD checks size only and does not establish checksum integrity. The upload verification worker performs the initial content checksum check.

## Provider sandbox checks

Configure a protected GitHub environment named `provider-sandbox` with dedicated, non-production R2 and B2 buckets. Set the environment secrets `SANDBOX_R2_ACCOUNT_ID`, `SANDBOX_R2_BUCKET`, `SANDBOX_R2_ACCESS_KEY`, `SANDBOX_R2_SECRET_KEY`, `SANDBOX_B2_REGION`, `SANDBOX_B2_BUCKET`, `SANDBOX_B2_ACCESS_KEY`, `SANDBOX_B2_SECRET_KEY` and `SANDBOX_WEB_ORIGIN` for the permitted web origin.

Run the Storage provider sandbox workflow and enter `SANDBOX`. Each provider creates a random object under `fenlow-sandbox-check/`, checks signed upload, multipart listing and completion, signed download, object size and abort, and deletes its object. Restrict credentials to the sandbox buckets. Configure lifecycle cleanup for abandoned multipart uploads in case a runner stops before cleanup.

The check also sends PUT and GET CORS preflights for the configured origin. Review production bucket policies and browser behavior separately before release.
