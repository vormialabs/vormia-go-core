# Changelog

All notable changes to `vormia-go-core` are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [v1.1.0] - 2026-08-07

### Added

- **config:** `Prefixed(prefix string) map[string]string` — returns every key that
  starts with `prefix`, with the prefix stripped from the returned keys. Domain-
  neutral (usable for `DB_`, `CACHE_`, `MAIL_`, or any other namespace). Higher
  layers (e.g. `vormia-go`) can use it to read named config groups without core
  encoding database or connection concepts.

### Documentation

- README Configuration section documents `Prefixed`; status / install pin updated to `v1.1.0`.
- `aiguide/GUIDE.md` and `aiguide/CURSOR_CODEX_MCP_GUIDE.md` updated with `Prefixed` usage and AI rules (keep core DB-agnostic).

## [v1.0.0] - 2026-08-04

First stable release. The public API of the foundation packages is now considered
stable under [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

### Added

- Full Vormia app scaffolding examples in the README (PostgreSQL default, optional
  MySQL / SQLite / Redis swaps, Chi driver wiring).
- AI guide section covering typical consumer `main` structure and when not to call
  `lifecycle.WaitForSignal` under a kernel `Run`.

### Stable packages

- **container** — DI with singleton + transient bindings, `ServiceProvider`,
  single-flight resolution, cycle detection, panic-safe factories
- **config** — `.env` + OS environment loading with typed getters
- **logger** — leveled logging (stdout, writer, file)
- **events** — sync + async dispatch with panic observation via `OnPanic`
- **lifecycle** — ordered boot/shutdown hooks and signal handling
- **context** — typed context keys + mutable request `ValueBag`
- **errors** — wrap / `Exception` / pluggable `Handler`

### Requirements

- Go 1.21+
- Standard library only (no third-party module dependencies)

## [v0.0.2] - 2026-07-28

### Added

- **events:** `Dispatcher.OnPanic(fn)` — register a handler to observe panics
  recovered from `DispatchAsync` listeners. Previously panics were silently
  discarded; they are still recovered either way, so one bad listener cannot
  kill others.
- **container:** test suite covering concurrent resolution, cycle detection,
  and factory panic recovery (`container/container_test.go`).

### Changed

- **go.mod:** minimum Go version lowered from `1.26.4` to `1.21` for broader
  compatibility with consuming projects.
- **container:** singleton resolution is now single-flight — concurrent
  `Resolve` calls for the same singleton run the factory exactly once, and the
  other callers wait for the winner and receive the cached instance.
- **container:** cycle detection is now per-goroutine, so two goroutines
  resolving the same service concurrently are no longer misreported as a
  cyclic dependency.
- **config:** `Load` now parses the whole file before applying any values, so
  an invalid line leaves the config untouched instead of partially applied.
- **config:** `GetBool` now also accepts `int64` and `float64` values
  (non-zero is `true`).
- **lifecycle:** `Boot` and `Shutdown` are serialized with a mutex, and
  `Booted()` is backed by an atomic — all three are now safe to call from any
  goroutine.

### Fixed

- **container:** a factory that panics no longer poisons its binding; the
  panic propagates to the caller and the service can be resolved again
  afterwards.
- **logger:** `FileLogger` writes racing with (or arriving after) `Close` no
  longer hit a closed file — after `Close`, log lines safely go to stdout
  only.

### Documentation

- README revised to clarify project scope and expand usage examples.
- Added AI/editor integration guides under `aiguide/`.

## [v0.0.1] - 2026-07-23

### Added

- Initial release of the `vormia-go-core` foundation packages:
  - **container:** thread-safe dependency injection container with singleton
    and factory bindings and cycle detection.
  - **config:** key/value configuration store with file loading and typed
    getters (`GetString`, `GetInt`, `GetBool`, ...).
  - **events:** synchronous and asynchronous event dispatcher with panic
    recovery in async listeners.
  - **lifecycle:** application boot/shutdown orchestration with prioritized
    hooks; shutdown collects all hook errors via `errors.Join`.
  - **logger:** `Logger` interface with stdout and file (mirrored to stdout)
    implementations.

[v1.1.0]: https://github.com/vormialabs/vormia-go-core/compare/v1.0.0...v1.1.0
[v1.0.0]: https://github.com/vormialabs/vormia-go-core/compare/v0.0.2...v1.0.0
[v0.0.2]: https://github.com/vormialabs/vormia-go-core/compare/v0.0.1...v0.0.2
[v0.0.1]: https://github.com/vormialabs/vormia-go-core/releases/tag/v0.0.1
