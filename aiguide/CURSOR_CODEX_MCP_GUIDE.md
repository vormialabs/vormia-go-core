# AI IDE Guide — vormia-go-core

Instructions for AI coding assistants (Cursor, GitHub Copilot, OpenAI Codex, Claude Code, Windsurf, and MCP-based agents) working **with** or **on** `github.com/vormialabs/vormia-go-core`.

Use this file two ways:

1. **Consuming the package** — copy the [Rules of Use](#rules-of-use) into your project's AI rules file so generated code uses the package correctly. For a full app scaffold, follow [Typical consumer main](#typical-consumer-main-vormia-stack).
2. **Contributing to this repo** — point your AI tool at this file directly; the [Contributor Rules](#contributor-rules) and [Commands](#commands) sections apply.

### Where to put these rules

| Tool | Location |
|---|---|
| Cursor | `.cursor/rules/vormia-core.mdc` or legacy `.cursorrules` |
| Claude Code | `CLAUDE.md` (repo root), or `@CURSOR_CODEX_MCP_GUIDE.md` import |
| Codex / OpenAI agents | `AGENTS.md` (repo root) |
| Copilot | `.github/copilot-instructions.md` |
| Windsurf | `.windsurf/rules/` |
| Generic MCP agent | Add this file to the agent's context / system prompt |

---

## Package facts (AI must know)

- Module: `github.com/vormialabs/vormia-go-core` — minimum Go **1.21**.
- **Standard library only.** Zero third-party dependencies. Never add one.
- Seven packages: `container` (DI), `config` (env/config store), `logger` (leveled logging), `events` (pub/sub), `lifecycle` (app boot/shutdown), `context` (typed keys + ValueBag), `errors` (wrapping + Exception).
- Everything mutable is thread-safe. Factories, hooks, and listeners run user code *outside* internal locks.
- Full API semantics: see [GUIDE.md](GUIDE.md). Quick-starts: see [README.md](README.md).

---

## Typical consumer main (Vormia stack)

When scaffolding a full Vormia app, generate this shape. **PostgreSQL is the default DB.** Also require `vormia-go`, `vormia-go-driver-chi`, and the chosen DB/cache drivers — they are not part of this module. Strip unused pieces (e.g. no DB → omit `Open` / `WithDB`). Kernel apps: **do not** also wire `lifecycle.WaitForSignal` — `k.Run` owns SIGINT/SIGTERM.

```go
package main

import (
	"net/http"

	chi "github.com/vormialabs/vormia-go-driver-chi"
	postgres "github.com/vormialabs/vormia-go-driver-postgresql"

	"github.com/vormialabs/vormia-go-core/config"
	"github.com/vormialabs/vormia-go-core/logger"
	"github.com/vormialabs/vormia-go/app"
	"github.com/vormialabs/vormia-go/contract"
)

func main() {
	cfg := config.New()
	_ = cfg.Load(".env")
	cfg.LoadEnv()

	log := logger.NewStdoutLogger()
	log.SetLevel(logger.ParseLevel(cfg.GetString("LOG_LEVEL", "info")))
	log.Info("starting", map[string]interface{}{
		"app": cfg.GetString("APP_NAME", "storage-engine"),
	})

	db, err := postgres.Open(postgres.Config{
		Host:     cfg.GetString("DB_HOST", "localhost"),
		User:     cfg.GetString("DB_USER", "app"),
		Password: cfg.GetString("DB_PASSWORD", "secret"),
		Database: cfg.GetString("DB_NAME", "storage-engine"),
	})
	if err != nil {
		panic(err)
	}

	k := app.New(chi.New(), app.WithDB(db))

	k.Routes(func(r contract.Router) {
		r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("ok"))
		})
	})

	if err := k.Run(":8080"); err != nil {
		panic(err)
	}
}
```

### Driver swaps (replace the Postgres `Open` + import)

- **MySQL:** `mysql "github.com/vormialabs/vormia-go-driver-mysql"` → `mysql.Open(mysql.Config{Host, User, Password, Database})`
- **SQLite:** `sqlite "github.com/vormialabs/vormia-go-driver-sqlite"` → `sqlite.Open(sqlite.Config{Path, ForeignKeys: true})`
- **Redis (optional cache):** `redis "github.com/vormialabs/vormia-go-driver-redis"` → `redis.Open(redis.Config{Addr})` then `app.New(chi.New(), app.WithDB(db), app.WithCache(cache))`

Handlers always use `contract.Database` / `contract.Cache` — only `main` names a concrete driver.

---

## Rules of Use

Rules for AI-generated code that consumes this package.

### Container (DI)

- ALWAYS handle the error from `Resolve`; use `Get(name, default)` only when a fallback value is truly acceptable.
- Service names are string keys — define them as constants, not inline literals scattered across files.
- Use `Register` for stateful/shared services (DB pools, clients); `RegisterTransient` for per-use values.
- Type-assert resolved values immediately and fail loudly:
  ```go
  db, ok := c.Get("db", nil).(*sql.DB)
  if !ok { /* fail fast */ }
  ```
- Wire modules through `ServiceProvider` (`Register` then `Boot`), not ad-hoc registration in `main`.
- NEVER have a factory spawn a goroutine that resolves back into its own service — that deadlocks. Same-goroutine cycles return `ErrCyclicDependency`.
- Match container errors with `errors.As` against `*container.ErrNotFound` / `*container.ErrCyclicDependency`, not string comparison.

### Config

- Load order matters: `cfg.Load(".env")` first, `cfg.LoadEnv()` second — OS environment must win.
- Use typed getters with sane defaults (`GetInt`, `GetBool`, `GetString`); never parse raw `Get` output by hand.
- Validate required keys once at startup with `cfg.Require("KEY1", "KEY2")` inside a boot hook.
- A missing `.env` file is not an error — do not "fix" that.
- For namespaced groups of keys, use `cfg.Prefixed("PREFIX_")` — it returns a `map[string]string` with the prefix stripped. Prefer this over filtering `All()` by hand.
- `Prefixed` is domain-neutral. Do **not** add `Connection` / `DBConfig` / driver types or encode `DB_<NAME>_*` rules in this module — that belongs in `vormia-go`. Core only reads keys by prefix.

### Logger

- Depend on the `logger.Logger` interface, never a concrete logger type.
- Pass structured data via the context map, not by formatting into the message string:
  ```go
  log.Info("user created", map[string]interface{}{"user_id": id})
  ```
- Set the level from config: `log.SetLevel(logger.ParseLevel(cfg.GetString("LOG_LEVEL", "info")))`.
- If you create a `FileLogger`, register its `Close` as a shutdown hook.

### Events

- `Dispatch` is synchronous and in registration order; `DispatchAsync` returns a `Waiter` — call `Wait()` when completion matters.
- ALWAYS register an `OnPanic` handler on dispatchers that use `DispatchAsync`; otherwise listener panics vanish silently.
- No replay/buffering exists — register listeners before dispatching.

### Lifecycle

- **Core-only apps** (no `vormia-go` kernel): thin `main` — create `lifecycle.NewApp()`, load config, register providers/hooks, `Boot()`, `WaitForSignal()`.
- **Kernel apps** (`vormia-go`): open drivers → `app.New` → `Routes` → `k.Run`. Do **not** also call `lifecycle.WaitForSignal` — that double-handles SIGINT/SIGTERM. See [Typical consumer main](#typical-consumer-main-vormia-stack).
- Boot hooks: lower priority runs first. Shutdown runs in reverse — acquire in boot order, release in reverse automatically.
- Boot hooks return an error to abort startup (fail fast). Shutdown hooks always all run; errors are joined.
- Call `SetLogger`/`SetConfig` during setup only, before `Boot`.

### Context & Errors

- Use `context.Key` typed keys or a `ValueBag` for request-scoped data; check `BagFrom(ctx) != nil` before use.
- Wrap errors on the way up: `errors.Wrap(err, "loading user")` — it returns nil for nil, so wrap unconditionally.
- Use `Exception` with a stable `Code` for errors that cross API boundaries; attach data with `.With(k, v)`, not string formatting.
- Route errors through a `Handler` (`LoggingHandler` in apps, `NopHandler` in tests) instead of ad-hoc `log.Error` calls.

---

## Contributor Rules

Rules for AI agents modifying this repository.

1. **No new dependencies.** `go.mod` must keep an empty require block. If a feature needs a third-party library, it belongs in a higher Vormia layer, not here.
2. **Don't raise the Go directive** above 1.21 without explicit maintainer approval — this is a foundation library; consumers inherit the floor.
3. **Preserve concurrency guarantees.** Any change to `container/resolver.go`, `lifecycle`, `events`, or `logger` must keep: single factory execution for singletons, per-goroutine cycle detection, panic-safe cleanup, and lock-free user-code execution (never call factories/hooks/listeners while holding an internal mutex).
4. **Tests are mandatory** for behavior changes, in the existing style: external test packages (`package container_test`), table-driven where natural, concurrency regressions verified with `-race`.
5. **Keep interfaces stable.** `Logger`, `EventDispatcher`, `ServiceContainer`, `ServiceProvider`, `Handler` are ecosystem contracts — additive changes only.
6. **Errors**: typed error structs matched via `errors.As`; wrap with `%w`; no `panic` in library code paths (panics may only propagate from user factories/listeners, with cleanup).
7. **Style**: `gofmt` clean, `go vet` clean, doc comments on every exported identifier, no stuttering names (`container.New`, not `container.NewContainer`).
8. **Every exported behavior documented** — update `GUIDE.md` and `README.md` when semantics change.

## Commands

AI agents should run these from the repo root and treat failures as blocking:

```bash
go build ./...                 # compile everything
go vet ./...                   # static analysis — must be clean
gofmt -l .                     # must print nothing
go test ./...                  # full suite
go test -race -count=2 ./...   # REQUIRED before finishing any concurrency-touching change
go test -run TestName ./container/   # single test during iteration
```

Definition of done for any change: build + vet + gofmt clean, full test suite passes with `-race`.

## Known pitfalls (do not "fix" these)

- `config.Load` ignores missing files — intentional.
- `Boot` stops at the first hook error; `Shutdown` never stops — intentional asymmetry.
- `DispatchAsync` swallows panics unless `OnPanic` is set — by design; the handler is the observability seam.
- Cross-goroutine self-resolution deadlocks in the container — documented trade-off of correct concurrent singletons.
- `FileLogger` logging after `Close` goes to stdout only — safe, intentional.

## Example prompts that work well

- "Register a Redis cache as a singleton via a `ServiceProvider`, with its close in a shutdown hook."
- "Add a `user.created` listener that sends a welcome email asynchronously, with panic reporting through the app logger."
- "Wire a new `PAYMENTS_API_KEY` config value: require it at boot, expose it through the container."
- "Write a table-driven test for `GetBool` covering string, int64, and float64 inputs."
- "Read a secondary config group with `cfg.Prefixed(\"DB_MYSQL2_\")` and assert bare `DB_*` keys do not leak in."
