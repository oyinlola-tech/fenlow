#!/usr/bin/env bash
set -euo pipefail
: "${OPENAPI_GENERATOR_JAR:?Set OPENAPI_GENERATOR_JAR to the pinned generator jar}"
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
contract="$root/packages/api-contracts/openapi.json"
java -jar "$OPENAPI_GENERATOR_JAR" generate -i "$contract" -g typescript-fetch \
  -o "$root/packages/api-client/generated"
java -jar "$OPENAPI_GENERATOR_JAR" generate -i "$contract" -g dart-dio \
  --additional-properties=pubName=fenlow_api_client,serializationLibrary=built_value \
  -o "$root/packages/dart-api-client"
