# Storage operations

Configure private R2 and B2 buckets with the variables in `.env.example`. The default placement is R2. Set `FENLOW_STORAGE_PLACEMENT=b2` to place new uploads on a configured B2 bucket. Existing objects retain their recorded provider and bucket. Keep old provider credentials available until those objects have been migrated.

Configure bucket CORS for the deployed web origin, PUT and GET, and the headers used by browser uploads. Restrict application keys to the required private buckets. Keep public bucket access disabled.

Uploads reserve quota before issuing short-lived multipart URLs. The worker streams completed objects to verify their SHA-256, size and detected media type before publishing them to the workspace. Only JPEG, PNG, GIF, WebP and MP4 are currently accepted. The worker aborts expired or canceled multipart sessions and removes failed objects. Configure a provider lifecycle rule to abort abandoned multipart uploads in case a process stops between provider creation and database persistence.

Guest upload requests have independent file and byte limits. Their creator must retain workspace management access. The creator is recorded as the sponsor for quota and audit attribution. Guest links expose no workspace membership or other files.

Delivery links can be revoked for new requests. Previously issued signed URLs remain valid until their expiry. Provider access, CORS and multipart behavior require verification against both providers in a dedicated sandbox.
