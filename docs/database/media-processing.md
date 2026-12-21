# Media processing data

Migration 024 adds workspace-scoped media metadata and derivative records. Each derivative references its original media row through a composite workspace key. Object keys point to separate private objects in the original provider and bucket.

Migration 025 adds expiring archive requests and their selected media IDs. Archive creation validates each file within the workspace and enqueues a River job in the same transaction. Workers recheck workspace ownership when reading each original. ZIP files stream to multipart storage without buffering entire originals. Archive links are issued only after a fresh membership check. Expiry cleanup deletes the object and marks the request expired.

Configure provider lifecycle rules to abort abandoned multipart uploads. Monitor failed jobs and storage cleanup. Archive and derivative storage is excluded from original-file quota accounting and incurs provider costs.
