# Repository Guidelines

## Project Structure & Module Organization

This directory is currently an empty project shell; it contains no source code, tests, assets, or build metadata. When adding code, place implementation files in a language-appropriate source directory such as `src/`, tests in a separate `tests/` directory, and static assets in `assets/`. Keep the repository root for build files, dependency manifests, and repository documentation.

## Build, Test, and Development Commands

No project-specific build or run commands exist yet. After initializing the project, document its exact commands here, for example `make build`, `npm test`, or `go test ./...`. Prefer reproducible commands that work from the repository root.

## Coding Style & Naming Conventions

Follow the idiomatic style for the language used. Use clear, descriptive names, one responsibility per file or module, and consistent formatting throughout the project. Once a formatter or linter is adopted, record the configuration and commands here, such as `gofmt`, `ruff format`, or `prettier --check`.

## Testing Guidelines

No tests or testing framework are present. When tests are introduced, name test files after the unit they cover and use the language's standard test suffix, such as `*_test.go` for Go or `*.test.js` for JavaScript. Add tests for public behavior, edge cases, and bug fixes before marking a change complete. Ensure the full test suite passes before submitting.

## Commit & Pull Request Guidelines

No commit history is available because this directory is not currently a Git repository, so no established commit convention can be inferred. Use short, imperative commit subjects, for example `Add input validation`. Pull requests should include a concise description of the change, the problem it solves, test evidence, and screenshots for user-visible changes. Link related issues and call out breaking changes or new configuration requirements explicitly.

## Additional Requirements

Do not commit secrets, credentials, generated build artifacts, or local environment files. Add any required ignore rules before introducing generated files.
