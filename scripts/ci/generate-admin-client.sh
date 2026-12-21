#!/usr/bin/env bash
set -euo pipefail
: "${OPENAPI_GENERATOR_JAR:?Set OPENAPI_GENERATOR_JAR}"
java -jar "$OPENAPI_GENERATOR_JAR" generate \
  -i packages/api-contracts/openapi.json -g typescript-fetch \
  -o packages/admin-api-client/generated
