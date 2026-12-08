# Repository Guidelines

## Project Structure & Module Organization

This is a Wails v3 desktop application. Keep Wails wiring in `main.go`, domain services in `internal/app`, BaiduPCS-Go adaptation in `internal/baidu`, rename rules in `internal/renamer`, delete matching in `internal/deleter`, and sessions in `internal/session`. Vue source lives in `frontend/src`, generated bindings in `frontend/bindings`, and platform assets in `build/`. Design documents belong in `docs/superpowers/`.

## Build, Test, and Development Commands

```bash
git submodule update --init --recursive
npm --prefix frontend install
wails3 generate bindings -clean -ts -i -d frontend/bindings
wails3 dev
./scripts/build.sh windows-amd64
./scripts/package.sh all
```

Run `go test ./... -race` and `go vet ./...` before every commit. Run `npm --prefix frontend run build` after frontend changes and `wails3 build` before release. Ensure `$(go env GOPATH)/bin` is on `PATH`.

## Coding Style & Naming Conventions

Use `gofmt` for Go and the existing Vue TypeScript style. Exported Go types use PascalCase; JSON fields use lower camelCase. Keep Wails services focused by domain and register methods only on exported service types. Generated binding files must not be edited manually.

## Testing Guidelines

Use table-driven Go tests for rename rules, conflicts, policies, adapters, and services. Test behavior through public methods and inject fake `baidu.Client` or `session.Store` implementations. Run the full race-enabled suite before submitting. Real Baidu operations require a disposable test directory and must not run in automated tests.

## Commit & Pull Request Guidelines

Use short imperative commit messages such as `feat: add rename preview`. Pull requests must describe the change, list verification commands, and include screenshots for UI changes. Link related issues and call out changes to generated bindings, submodules, permissions, or packaging.

## Security & Configuration

Never commit Cookies, `BDUSS`, `STOKEN`, access tokens, or credential-manager dumps. Do not log Cookie values. Login persistence uses the system keyring, then a `0600` app config file, then BaiduPCS-Go config. Account updates must preserve unknown BaiduPCS-Go config fields, keep `0600` permissions, and create a `.bak` before atomic writes. Keep `third_party/BaiduPCS-Go` pinned at v4.0.2 unless the dependency and documentation are updated together.

The project is licensed under GPL-3.0 because BaiduPCS-Go links Baidu-Login's GPL-3.0 `bdcrypto` package. Preserve compatible licensing and third-party notices when adding dependencies.
