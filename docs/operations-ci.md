# GitHub Actions

All builds, checks, code generation and formatting run on GitHub-hosted runners. No local SDKs, dependency installs, databases or builds are needed.

## Run CI

Put the repository on GitHub with `/.github/workflows` included and enable Actions. Open **Actions → Fenlow CI → Run workflow**, or open a pull request. Pushes to main, master and develop also start CI.

The workflow generates API clients and staff SQL code on the runner. Separate jobs check the web app, Go formatting and lint, Go integration tests with PostgreSQL and Redis, repository rules, Flutter and Android, and the Tauri admin on Linux, Windows and macOS. The Android debug APK is available as a workflow artifact when its build succeeds. For an unsigned iOS build, enable **build_ios** when dispatching CI.

## Format and resolve locks

On a feature branch, run **Format Fenlow on GitHub** and enter `FORMAT`. It formats source and resolves lockfiles on GitHub, commits changes to that branch, then dispatches CI. The workflow requires permission to write contents and dispatch Actions. Branch protection may prevent the push. Review the formatting commit and CI results before merging.

## API clients

CI regenerates clients in its temporary workspace. To obtain the generated source as a downloadable artifact, run **Generate Fenlow API clients**. On a feature branch, entering `GENERATE` also commits changed generated clients and dispatches CI. Without confirmation it only uploads the artifact.

## Troubleshooting

Open a failed job in Actions to see its logs. Formatting failures can be addressed with the formatting workflow. Other failures may require source fixes and another CI run. The jobs use temporary services and do not deploy or access production accounts. Platform signing and distribution are separate steps.
