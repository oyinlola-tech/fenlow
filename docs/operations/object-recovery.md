# Private object recovery

Use a dedicated backup identity with read-only access to the Fenlow source bucket and write access to a separate backup destination. Configure an rclone `crypt` remote over that destination, with filename encryption enabled. Keep the rclone configuration, encryption passwords and recovery copies in an approved secrets system. Never commit them. R2 and B2 can be configured through rclone's S3-compatible or native backends as appropriate.

Set `FENLOW_OBJECT_SOURCE` to the private source remote and bucket path. Set `FENLOW_OBJECT_SNAPSHOT` to a unique path on the encrypted remote, for example `vault:fenlow/2026-12-21T120000Z`. Run

```bash
bash scripts/operations/backup-objects.sh
```

The script copies without deleting source or destination objects, verifies content by downloading both sides, and writes a completion marker only after verification. Run one writer per snapshot path. A failed snapshot must be investigated before using a new path. Freeze object mutations during a coordinated backup or use provider versioning and an independently recorded object manifest. A live copy is not an atomic snapshot. Retain matching PostgreSQL backups and key versions.

For recovery, provision a separate empty bucket or prefix. Restrict the restore identity to that destination. Set `FENLOW_OBJECT_SNAPSHOT` to the completed encrypted snapshot, and set `FENLOW_OBJECT_RESTORE` and `FENLOW_OBJECT_RESTORE_CONFIRM` to the identical isolated destination path. Run

```bash
bash scripts/operations/restore-objects.sh
```

The script rejects incomplete snapshots and nonempty destinations, then copies and verifies the restored content. Remote names can alias the same underlying storage, so independently confirm the destination and credentials are isolated. Do not direct production traffic at a restored environment until database references, tenant isolation, encryption keys and object integrity have been reconciled. Keep billing and notification workers disabled during drills.

GitHub exercises the scripts against a local encrypted rclone remote. Provider permissions, retention, versioning, recovery objectives and live R2/B2 recovery still require deployment-specific drills.
