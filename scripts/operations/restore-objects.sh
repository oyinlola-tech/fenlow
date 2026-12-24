#!/usr/bin/env bash
set -euo pipefail
umask 077

: "${FENLOW_OBJECT_SNAPSHOT:?Set the encrypted crypt remote snapshot path}"
: "${FENLOW_OBJECT_RESTORE:?Set an isolated restore bucket path}"
: "${FENLOW_OBJECT_RESTORE_CONFIRM:?Confirm the exact restore bucket path}"
if [[ "$FENLOW_OBJECT_RESTORE" != "$FENLOW_OBJECT_RESTORE_CONFIRM" ||
      "$FENLOW_OBJECT_RESTORE" == "$FENLOW_OBJECT_SNAPSHOT" ]]; then
  printf '%s\n' 'Restore target confirmation failed.' >&2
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

marker=$(rclone cat "$FENLOW_OBJECT_SNAPSHOT/complete")
if [[ "$marker" != 'fenlow-object-snapshot-v1' ]]; then
  printf '%s\n' 'Snapshot completion marker is invalid.' >&2
  exit 1
fi

existing=$(rclone lsf "$FENLOW_OBJECT_RESTORE" --max-depth 1)
if [[ -n "$existing" ]]; then
  printf '%s\n' 'Restore target must be empty.' >&2
  exit 1
fi

rclone copy "$FENLOW_OBJECT_SNAPSHOT/data" "$FENLOW_OBJECT_RESTORE" --immutable
rclone check "$FENLOW_OBJECT_SNAPSHOT/data" "$FENLOW_OBJECT_RESTORE" --download
printf '%s\n' 'Object restore verified.'
