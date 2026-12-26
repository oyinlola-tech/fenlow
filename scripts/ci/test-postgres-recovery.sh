#!/usr/bin/env bash
set -euo pipefail
umask 077

directory=$(mktemp -d)
trap 'rm -rf -- "$directory"' EXIT
export FENLOW_BACKUP_IDENTITY="$directory/identity"
age-keygen -o "$FENLOW_BACKUP_IDENTITY" 2>/dev/null
export FENLOW_BACKUP_RECIPIENT
FENLOW_BACKUP_RECIPIENT=$(age-keygen -y "$FENLOW_BACKUP_IDENTITY")

createdb "$PGDATABASE"
createdb "$FENLOW_RESTORE_DATABASE"
psql --set=ON_ERROR_STOP=1 --command="CREATE TABLE recovery_probe (id integer PRIMARY KEY, value text NOT NULL); INSERT INTO recovery_probe VALUES (1, 'original');"
bash scripts/operations/backup-postgres.sh "$directory/backup.age"
if bash scripts/operations/backup-postgres.sh "$directory/backup.age"; then
  exit 1
fi
cp "$directory/backup.age" "$directory/corrupt.age"
truncate -s -8 "$directory/corrupt.age"
if bash scripts/operations/restore-postgres.sh "$directory/corrupt.age"; then
  exit 1
fi
bash scripts/operations/restore-postgres.sh "$directory/backup.age"
value=$(psql --dbname="$FENLOW_RESTORE_DATABASE" --tuples-only --no-align --set=ON_ERROR_STOP=1 --command='SELECT value FROM recovery_probe WHERE id=1')
[[ "$value" == original ]]
if bash scripts/operations/restore-postgres.sh "$directory/backup.age"; then
  exit 1
fi
