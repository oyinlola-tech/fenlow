#!/usr/bin/env bash
set -euo pipefail
umask 077

directory=$(mktemp -d)
trap 'rm -rf -- "$directory"' EXIT
mkdir -p "$directory/source/nested" "$directory/encrypted" "$directory/restore"
printf '%s' 'original media bytes' > "$directory/source/nested/original"
password=$(rclone obscure 'ci-only-encryption-password')
cat > "$directory/rclone.conf" <<CONFIG
[encrypted]
type = crypt
remote = $directory/encrypted
password = $password
CONFIG
export RCLONE_CONFIG="$directory/rclone.conf"
export FENLOW_OBJECT_SOURCE="$directory/source"
export FENLOW_OBJECT_SNAPSHOT="encrypted:campaign-snapshot"
export FENLOW_OBJECT_RESTORE="$directory/restore"
export FENLOW_OBJECT_RESTORE_CONFIRM="$directory/restore"

bash scripts/operations/backup-objects.sh
if bash scripts/operations/backup-objects.sh; then exit 1; fi
bash scripts/operations/restore-objects.sh
cmp "$directory/source/nested/original" "$directory/restore/nested/original"
if bash scripts/operations/restore-objects.sh; then exit 1; fi
export FENLOW_OBJECT_SNAPSHOT="encrypted:incomplete"
export FENLOW_OBJECT_RESTORE="$directory/empty"
export FENLOW_OBJECT_RESTORE_CONFIRM="$directory/empty"
mkdir "$directory/empty"
if bash scripts/operations/restore-objects.sh; then exit 1; fi
