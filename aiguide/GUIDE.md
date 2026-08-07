# Vormia Go Core — Package Guide

This guide explains what each package in `vormia-go-core` does, how it works internally, and how the pieces fit together. For quick-start snippets, see the [README](README.md).

`vormia-go-core` is the foundation layer of the Vormia ecosystem. It has **zero third-party dependencies** — everything is built on the Go standard library. Higher layers (HTTP, database, framework modules) build on these seven packages:

| Package | Purpose |
|---|---|
| `container` | Dependency injection (singleton + transient services, providers) |
| `config` | Key/value configuration from `.env` / OS env; typed getters + `Prefixed` |
| `logger` | Leveled logging to stdout or file |
| `events` | Sync and async publish/subscribe |
| `lifecycle` | App object with ordered boot/shutdown hooks and signal handling |
| `context` | Typed context keys and request-scoped value bags |
| `errors` | Error wrapping, rich `Exception` type, error handlers |

---

## `container` — Dependency Injection

### What it does

The container maps string names to **factories** (`func() interface{}`) and hands back instances on demand. It is how Vormia modules wire services without hard-coding constructors in `main`.

Two binding kinds:

- **Singleton** (`Register`) — the factory runs once, on first `Resolve`; every later `Resolve` returns the cached instance.
- **Transient** (`RegisterTransient`) — the factory runs on every `Resolve`.

```go
c := container.New()
c.Register("db", func() interface{} { return connectDB() })      // singleton
c.RegisterTransient("uuid", func() interface{} { return newID() }) // fresh each time

db, err := c.Resolve("db")          // error if missing or cyclic
v := c.Get("cache", defaultCache)   // default instead of error
ok := c.Has("db")                   // existence check
```

### How it works

Bindings live in a mutex-guarded map. `Resolve` releases the lock while a factory runs, so factories can resolve their own dependencies (nested `Resolve` calls).

Concurrency guarantees:

- **Single execution for singletons.** If several goroutines resolve the same unresolved singleton at once, one runs the factory; the others wait on an in-flight channel and receive the cached instance. The factory never runs twice.
- **Per-goroutine cycle detection.** A factory that (directly or through other factories) resolves its own service *on the same goroutine* gets `ErrCyclicDependency`. Concurrent resolution from other goroutines is not mistaken for a cycle. Caveat: a factory that spawns a *new goroutine* which resolves back into itself will deadlock rather than error — don't do that.
- **Panic safety.** If a factory panics, the panic propagates to the caller but the container stays clean: the service can be resolved again.
- **Replacement safety.** Re-registering a name while its old factory is mid-run does not cache the old result into the new binding.

Errors are typed — match with `errors.As`:

```go
var nf *container.ErrNotFound
var cyc *container.ErrCyclicDependency
```

### Service providers

`ServiceProvider` is the module-wiring contract: `Register(c)` binds services, `Boot(c)` runs after *all* providers registered (for cross-service setup). `RegisterProviders(c, p1, p2, ...)` runs every `Register` first, then every `Boot`, stopping at the first error. This two-phase order means a provider's `Boot` can safely resolve services registered by another provider.

---

## `config` — Configuration

### What it does

A thread-safe key/value store with typed getters and `.env` loading:

```go
cfg := config.New()
cfg.Load(".env")   // merge file (missing file is NOT an error)
cfg.LoadEnv()      // merge OS environment (called last, OS wins)

port := cfg.GetInt("PORT", 8080)
debug := cfg.GetBool("APP_DEBUG", false)
name := cfg.GetString("APP_NAME", "vormia")
err := cfg.Require("DB_HOST", "DB_USER")  // one error listing all missing keys

// Prefixed: all keys under a prefix, prefix stripped (generic — not DB-specific).
group := cfg.Prefixed("DB_MYSQL2_") // {"HOST": "...", "PORT": "3306", ...}
```

### How it works

- **`Load(path)`** parses `KEY=VALUE` lines; supports `# comments`, blank lines, `export KEY=VALUE`, and single/double-quoted values. The whole file is parsed *before* anything is applied, so an invalid line leaves the config untouched. A missing file is silently ignored (local-dev friendly).
- **Precedence is call order** — later calls overwrite earlier keys. The conventional order is `Load(".env")` then `LoadEnv()` so real environment variables win.
- **Typed getters never fail** — they return the provided default when the key is missing or unparsable. `GetInt` accepts `int`, `int64`, `float64`, and numeric strings. `GetBool` accepts `bool`, numbers (non-zero = true), and the strings `true/false`, `1/0`, `yes/no`, `on/off` (case-insensitive).
- `Get` returns the raw `interface{}`; `All` returns a shallow copy of the map; `Has` distinguishes "missing" from "set to empty".
- **`Prefixed(prefix)`** returns a new `map[string]string` of every key that starts with `prefix`, with that prefix removed from the returned keys. Values are stringified (`fmt.Sprint`). Bare keys that do not share the prefix are never included (e.g. `DB_HOST` does not appear in `Prefixed("DB_MYSQL2_")`). Core does **not** encode naming conventions for databases or connections — callers choose the prefix; higher layers (`vormia-go`) own any `DB_<NAME>_*` rules.

---

## `logger` — Logging

### What it does

A small leveled-logging abstraction every Vormia package logs through:

```go
type Logger interface {
    Debug(message string, context map[string]interface{})
    Info(message string, context map[string]interface{})
    Warn(message string, context map[string]interface{})
    Error(message string, err error, context map[string]interface{})
    SetLevel(level Level)
}
```

Levels: `LevelDebug < LevelInfo < LevelWarn < LevelError`. Messages below the set level are dropped. `ParseLevel("debug")` converts config strings (unknown values fall back to `LevelInfo`).

### Implementations

- **`NewStdoutLogger()`** — writes one line per message to stdout: `[LEVEL] timestamp message error=... key=value ...`. Context keys are sorted for deterministic output. Default level is `LevelInfo`.
- **`NewWriterLogger(w)`** — same format, any `io.Writer` (useful in tests with a `bytes.Buffer`).
- **`NewFileLogger(path)`** — creates the parent directory if needed, appends to the file, and mirrors every line to stdout. `Close()` stops file writes and closes the file; logging *after* Close is safe and still reaches stdout.

All implementations are safe for concurrent use.

---

## `events` — Publish/Subscribe

### What it does

A synchronous dispatcher with an async option, used for decoupled notifications (e.g. "user.created" → send welcome email):

```go
d := events.NewDispatcher()
d.Listen("user.created", func(payload interface{}) { ... })
d.Dispatch("user.created", user)              // runs listeners inline, in order

w := d.DispatchAsync("user.created", user)    // one goroutine per listener
w.Wait()                                      // optional: block until all done
```

### How it works

- **`Dispatch`** copies the listener slice under a read-lock, then invokes callbacks *outside* the lock — listeners may safely register more listeners or dispatch other events.
- **`DispatchAsync`** runs each listener in its own goroutine and returns a `Waiter`. Panics in listeners are recovered so one bad listener can't kill the others. By default recovered panics are discarded; register an observer to see them:

```go
d.OnPanic(func(event string, recovered interface{}) {
    log.Error("listener panicked", nil, map[string]interface{}{"event": event, "panic": recovered})
})
```

- **`ListenTo(event, listener)`** adapts a struct implementing `Listener` (`Handle(payload)`) onto `Listen`.
- `HasListeners(event)` and `Forget(event)` round out the API.

Delivery is at-most-once per registered listener per dispatch; there is no buffering or replay — a listener registered after `Dispatch` misses that event.

---

## `lifecycle` — Application Lifecycle

### What it does

`App` is the composition root: it owns a container, a config store, a logger, and ordered boot/shutdown hooks.

```go
app := lifecycle.NewApp()
app.Config().Load(".env")

app.OnBoot(func() error { return openDB(app) })
app.OnBootWithPriority(-10, func() error { return loadConfigFirst(app) }) // lower runs first
app.OnShutdown(func() error { return closeDB(app) })

if err := app.Boot(); err != nil { log.Fatal(err) }
app.WaitForSignal() // blocks until SIGINT/SIGTERM, then runs Shutdown
```

### How it works

- **Boot order**: hooks sorted by priority ascending, ties broken by registration order. `Boot` stops at the **first error** (fail fast — a half-configured app should not start) and only marks the app booted on full success.
- **Shutdown order**: the reverse — priority descending, reverse registration within a priority. So resources built up in boot order are torn down in reverse, like deferred calls. `Shutdown` runs **every** hook even if some fail and returns all failures joined into one error.
- **Concurrency**: `Boot` and `Shutdown` are serialized by a mutex; `Booted()` is an atomic read, safe from any goroutine. Booting twice returns an error; `Shutdown` resets the flag so a booted→shutdown→boot cycle works (useful in tests).
- **`WaitForSignal`** uses `signal.NotifyContext` for SIGINT/SIGTERM and is meant to be the last line of `main`.
- `SetLogger` / `SetConfig` swap implementations (e.g. replace the default stdout logger with a `FileLogger`) — do this during setup, before other goroutines use the app.

---

## `context` — Context Utilities

### What it does

Two small additions on top of stdlib `context`:

1. **Typed keys.** `context.Key` is a distinct string type, so Vormia values can't collide with other packages' context keys:

```go
const UserIDKey = vctx.Key("user_id")
ctx = vctx.WithValue(ctx, UserIDKey, "u-42")
id := vctx.Value(ctx, UserIDKey)
```

2. **`ValueBag`** — a *mutable*, mutex-guarded map for request-scoped data. Stdlib context values are immutable (each `WithValue` makes a new context); a bag is attached **once** and then written freely by middleware and handlers downstream:

```go
bag := vctx.NewValueBag()
ctx = vctx.WithBag(ctx, bag)

// anywhere downstream:
if b := vctx.BagFrom(ctx); b != nil {
    b.Set("trace_id", tid)
    v := b.GetString("trace_id", "")
}
```

The bag key is an unexported struct type, so only this package can attach/retrieve it. `BagFrom` returns `nil` when no bag was attached — always check.

---

## `errors` — Error Handling

### What it does

Three layers:

1. **Stdlib passthroughs** (`New`, `Is`, `As`, `Join`, `Unwrap`) so callers import one errors package.
2. **Wrapping**: `Wrap(err, "opening config")` / `Wrapf(err, "user %d", id)` annotate with context while preserving the chain (`%w`); both return `nil` for a `nil` err, so they can wrap unconditionally.
3. **`Exception`** — a rich error carrying a machine-readable `Code`, an optional `Cause`, and a `Context` map, built fluently:

```go
err := errors.NewException("payment failed", "PAY_DECLINED").
    WithCause(gatewayErr).
    With("order_id", 1234).
    With("amount", 5000)
```

`Exception` implements `Unwrap`, so `errors.Is(err, gatewayErr)` sees through it.

4. **Handlers** — the `Handler` interface (`Handle(err)`) is the pluggable "what do we do with errors" seam. `NewLoggingHandler(logger)` logs the error; if the chain contains an `Exception`, its context map and code are included as structured log fields. `NopHandler` discards (tests).

---

## How the pieces fit together

A typical Vormia application wires them like this:

```go
func main() {
    app := lifecycle.NewApp()

    // 1. Config: file first, OS env wins.
    app.Config().Load(".env")
    app.Config().LoadEnv()

    // 2. Logger: level from config, file logger in production.
    app.Logger().SetLevel(logger.ParseLevel(app.Config().GetString("LOG_LEVEL", "info")))

    // 3. Services: modules contribute providers into the container.
    container.RegisterProviders(app.Container(), dbProvider, cacheProvider)

    // 4. Events: cross-cutting listeners.
    dispatcher := events.NewDispatcher()
    app.Container().Register("events", func() interface{} { return dispatcher })

    // 5. Lifecycle: boot, serve, wait for signal, tear down in reverse.
    if err := app.Boot(); err != nil {
        app.Logger().Error("boot failed", err, nil)
        os.Exit(1)
    }
    app.WaitForSignal()
}
```

The dependency direction is strictly one-way: `lifecycle` depends on `container`, `config`, and `logger`; `errors` depends on `logger`; `events` and `context` depend on nothing. Nothing in this module imports HTTP, databases, or anything outside the standard library — those belong to higher Vormia layers.

## Design principles

- **Interfaces at the seams** (`Logger`, `EventDispatcher`, `ServiceContainer`, `Handler`, `ServiceProvider`) so higher layers can swap implementations without touching this module.
- **Fail fast on boot, fail soft at runtime**: `Boot` aborts on the first error; typed config getters and `Get`-with-default never abort.
- **Thread safety by default**: every mutable structure (container, config, dispatcher, loggers, value bag, hook registry) is safe for concurrent use.
- **No magic**: string-keyed services and explicit factories instead of reflection-based autowiring — resolution is traceable by grepping for the service name.
