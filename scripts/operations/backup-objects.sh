#!/usr/bin/env bash
set -euo pipefail
umask 077

: "${FENLOW_OBJECT_SOURCE:?Set the private source bucket path}"
: "${FENLOW_OBJECT_SNAPSHOT:?Set a new encrypted crypt remote snapshot path}"
if [[ "$FENLOW_OBJECT_SOURCE" == "$FENLOW_OBJECT_SNAPSHOT" ]]; then
  printf '%s\n' 'Source and snapshot must differ.' >&2
  exit 1
fi

if [[ ! "$FENLOW_OBJECT_SNAPSHOT" =~ ^([a-zA-Z0-9_-]+):[^/].+ ]]; then
  printf '%s\n' 'Use a named crypt remote and a snapshot path.' >&2
  exit 1
fi
remote=${BASH_REMATCH[1]}
if ! rclone config show "$remote" | grep -Eq '^type[[:space:]]*=[[:space:]]*crypt[[:space:]]*$'; then
  printf '%s\n' 'Snapshot remote must use rclone crypt.' >&2
  exit 1
fi

rclone mkdir "$FENLOW_OBJECT_SNAPSHOT"
existing=$(rclone lsf "$FENLOW_OBJECT_SNAPSHOT" --max-depth 1)
if [[ -n "$existing" ]]; then
  printf '%s\n' 'Snapshot destination must be empty.' >&2
  exit 1
fi

rclone copy "$FENLOW_OBJECT_SOURCE" "$FENLOW_OBJECT_SNAPSHOT/data" --immutable
rclone check "$FENLOW_OBJECT_SOURCE" "$FENLOW_OBJECT_SNAPSHOT/data" --download
printf '%s\n' 'fenlow-object-snapshot-v1' | rclone rcat "$FENLOW_OBJECT_SNAPSHOT/complete"
printf '%s\n' 'Encrypted object snapshot completed.'
