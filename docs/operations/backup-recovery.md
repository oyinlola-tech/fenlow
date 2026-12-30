# PostgreSQL backup and recovery

The scripts in `scripts/operations` use PostgreSQL custom-format dumps encrypted with age. They do not back up R2 or B2 objects, Redis state, deployment configuration, or key-management material. PostgreSQL is the source of truth for durable application records.

## Backup

Install matching PostgreSQL client tools and age on the backup host. Configure libpq connection settings through a protected service file or environment and a restricted password file. Set `PGDATABASE` to the source database name and `FENLOW_BACKUP_RECIPIENT` to the age public recipient. Run

```bash
bash scripts/operations/backup-postgres.sh /secure/backups/fenlow-YYYYMMDD.age
```

The destination must not already exist. The script writes an encrypted temporary file in the destination directory and links it into place only after a successful dump and encryption. Store backups in restricted, encrypted, independently protected storage with retention and monitoring. Keep the age identity in a separate secrets system and test recovery access. Schedule backups according to the required recovery point objective and monitor failures.

## Restore drill

Provision an isolated, empty PostgreSQL database with a name ending in `_restore`. Restrict network access and use a database role that cannot modify production. Configure libpq to point to the isolated server. Set `FENLOW_RESTORE_DATABASE` and `FENLOW_RESTORE_CONFIRM` to the same database name, and `FENLOW_BACKUP_IDENTITY` to the protected age identity file path.

```bash
bash scripts/operations/restore-postgres.sh /secure/backups/fenlow-YYYYMMDD.age
```

The script checks the connected database name and rejects existing user relations. It authenticates the encrypted backup before restoring in one transaction. Do not point application traffic at the restored database until an operator has reviewed migration history, integrity, tenant boundaries, billing records and object references. Restore only to an isolated environment. The script does not switch production traffic or remove databases.

For disaster recovery, restore the matching private media objects and their metadata using separately protected provider recovery procedures. Preserve originals, verify object sizes and checksums, and recover the application’s versioned encryption keys through the approved key-management process. Reconcile storage and billing before enabling writes. Keep payment and notification workers disabled during the drill to avoid external side effects.

The GitHub PostgreSQL recovery workflow exercises encryption, corruption rejection, successful restoration and nonempty-target rejection against an ephemeral database. It does not prove production backup scheduling, object recovery, key recovery or a recovery time objective. Record drill results and measure recovery time in the deployment environment.
