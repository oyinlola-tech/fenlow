# Engineering onboarding

Read the root AGENTS.md and the instructions in the application you are changing. Start with [the master plan](../architecture/master-plan.md), [web design](../design/web.md) and [staff access](../security/staff-access.md).

The web and admin applications use pnpm and shared design tokens. Flutter and Go retain native toolchains. The OpenAPI contract is in packages/api-contracts. SQL queries and migrations are in backend/database.

Use the GitHub Actions workflows for verification and generation. The project owner has requested that tests, builds and dependency installation run on GitHub. See [CI operations](../operations-ci.md) for formatting, native builds and generated clients.

Do not deploy admin access until staff keys, allowed origins, security notifications, database privileges and recovery procedures have been reviewed.
