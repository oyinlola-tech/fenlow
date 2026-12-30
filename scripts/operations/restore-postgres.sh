#!/usr/bin/env bash
set -euo pipefail
umask 077

: "${FENLOW_RESTORE_DATABASE:?Set the isolated restore database name}"
: "${FENLOW_RESTORE_CONFIRM:?Confirm the exact restore database name}"
: "${FENLOW_BACKUP_IDENTITY:?Set the age identity file path}"
target=$FENLOW_RESTORE_DATABASE
if [[ $# -ne 1 || ! "$target" =~ ^[a-zA-Z0-9_]+_restore$ || "$FENLOW_RESTORE_CONFIRM" != "$target" ]]; then
  printf '%s\n' 'An explicitly confirmed database ending in _restore is required.' >&2
  exit 1
fi

actual=$(psql --dbname="$target" --no-psqlrc --tuples-only --no-align --set=ON_ERROR_STOP=1 --command='SELECT current_database()')
if [[ "$actual" != "$target" ]]; then
  printf '%s\n' 'Restore database identity mismatch.' >&2
  exit 1
fi
objects=$(psql --dbname="$target" --no-psqlrc --tuples-only --no-align --set=ON_ERROR_STOP=1 --command="SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname NOT IN ('pg_catalog','information_schema') AND n.nspname NOT LIKE 'pg_toast%' AND n.nspname NOT LIKE 'pg_temp_%' AND c.relkind IN ('r','p','f','m','S','v')")
if [[ "$objects" != 0 ]]; then
  printf '%s\n' 'Restore target must be empty.' >&2
  exit 1
fi

directory=$(mktemp -d)
trap 'rm -rf -- "$directory"' EXIT
cp -- "$1" "$directory/backup.age"
age --decrypt --identity "$FENLOW_BACKUP_IDENTITY" "$directory/backup.age" > /dev/null
age --decrypt --identity "$FENLOW_BACKUP_IDENTITY" "$directory/backup.age" |
  pg_restore --dbname="$target" --no-owner --no-acl --exit-on-error --single-transaction

printf 'Restored encrypted backup to %s\n' "$target"
