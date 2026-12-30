#!/usr/bin/env bash
set -euo pipefail
umask 077

: "${PGDATABASE:?Set PGDATABASE to the source database name}"
: "${FENLOW_BACKUP_RECIPIENT:?Set the age public recipient}"
if [[ ! "$PGDATABASE" =~ ^[a-zA-Z0-9_]+$ || $# -ne 1 ]]; then
  printf '%s\n' 'Provide a database name and one output path.' >&2
  exit 1
fi

destination=$1
directory=$(dirname -- "$destination")
temporary=$(mktemp "$directory/.fenlow-backup.XXXXXX")
trap 'rm -f -- "$temporary"' EXIT

pg_dump --dbname="$PGDATABASE" --format=custom --no-owner --no-acl |
  age --recipient "$FENLOW_BACKUP_RECIPIENT" > "$temporary"

ln -- "$temporary" "$destination"
printf 'Encrypted backup created: %s\n' "$destination"
