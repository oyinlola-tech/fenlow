.PHONY: ci ci-status format format-check lint typecheck test build generate

ci:
	gh workflow run ci.yml

ci-status:
	gh run list --workflow ci.yml --limit 10

format:
	gh workflow run format.yml -f confirmation=FORMAT

format-check lint typecheck test build:
	gh workflow run ci.yml

generate:
	gh workflow run generate-clients.yml
