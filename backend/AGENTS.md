# Backend rules

Every Go source directory has an index.go, including cmd, database, tests, generated packages and nested services. Keep entry points focused and avoid artificial exports.

Use pgx and sqlc. Place SQL in database/queries and schema changes in migrations. Keep commands and queries separate. Enforce workspace and staff permissions in services, use transactions for sensitive changes and enqueue durable notifications transactionally.

Run gofmt, goimports, golangci-lint, tests and migration checks through GitHub Actions.
