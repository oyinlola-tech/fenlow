# Fenlow engineering master rules

Read docs/architecture/overview.md and docs/design/web.md before changing architecture or design. The web, mobile and desktop admin apps share the backend and visual language. The admin app has a separate staff authorization boundary.

Use Ansofra services with commands and queries. Keep controllers, routes, repositories and other shared layers central. Every Go source directory, including root-level directories, has an index.go. Use it for meaningful package entry declarations when needed. Do not add fake exports.

Keep handwritten source at or below 250 lines. Use descriptive names and semantic suffixes such as create_workspace.command.go and workspace.controller.go. TypeScript feature files use createWorkspace.command.ts and export-only index.ts barrels. Generated files and lockfiles are exempt from formatting and length rules.

Do not add explanatory, decorative or TODO comments to source. Generated headers and required tooling directives are allowed. Put explanations in documentation.

Use centralized permissions, limits, errors and configuration. Enforce authorization on the backend. Staff require MFA and separate sessions. Sensitive staff actions require recent authentication, fresh MFA, an explicit reason and immutable audit records. Never expose customer credentials, private media or conversations to support by default.

Preserve Afterimage design patterns and use shared semantic tokens. Keep light, dark and system preferences consistent.

Run formatting, code generation, checks, tests and builds in GitHub Actions. The user has requested no local verification, dependency installs or builds due to limited RAM and storage. Report any unverified work honestly.

The web frontend is the visual source of truth for all applications. Read docs/design/web.md before changing UI. Reuse packages/design-system tokens, fonts, logo and theme controls. Keep Flutter token mappings and font assets synchronized with the shared web tokens; GitHub CI checks this mapping. Preserve the Afterimage web composition and use native layouts for mobile. Document visual changes and review responsive, light, dark and system states in GitHub.
