REF ?= $(shell git branch --show-current)

.PHONY: ci ci-status format format-check lint typecheck test build generate android-preview

ci:
	gh workflow run ci.yml --ref "$(REF)"

ci-status:
	gh run list --workflow ci.yml --branch "$(REF)" --limit 10

format:
	gh workflow run format.yml --ref "$(REF)" -f confirmation=FORMAT

format-check lint typecheck test build: ci

generate:
	gh workflow run generate-clients.yml --ref "$(REF)" -f confirmation=GENERATE

android-preview:
	gh workflow run android-apk.yml --ref "$(REF)"
