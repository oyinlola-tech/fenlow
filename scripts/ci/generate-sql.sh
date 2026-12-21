#!/usr/bin/env bash
set -euo pipefail
: "${SQLC_BIN:?Set SQLC_BIN}"
cd backend
"$SQLC_BIN" generate -f database/admin-sqlc.yaml
"$SQLC_BIN" generate -f database/library-sqlc.yaml
"$SQLC_BIN" generate -f database/messaging-sqlc.yaml
"$SQLC_BIN" generate -f database/storage-sqlc.yaml
"$SQLC_BIN" generate -f database/sharing-sqlc.yaml
"$SQLC_BIN" generate -f database/billing-sqlc.yaml
"$SQLC_BIN" generate -f database/activity-sqlc.yaml
