# Vormia Go Core

Lightweight, battle-tested foundation for building scalable Go applications. 

**vormia-go-core** provides essential infrastructure patterns used by the entire Vormia ecosystem: dependency injection, configuration management, logging, event dispatching, lifecycle hooks, and error handling.

## Features

- **Dependency Injection Container** — Register and resolve services with automatic wiring
- **Configuration Management** — Load config from environment, files, or code
- **Logger Interface** — Abstract logging with pluggable implementations
- **Event System** — Publish and subscribe to application events
- **Lifecycle Hooks** — Boot and shutdown phases with ordered execution
- **Context Management** — Manage request-scoped values
- **Error Handling** — Unified error handling with context

## Installation

```bash
go get github.com/vormialabs/vormia-go-core@v2.0.0
```

## Quick Start

### Dependency Injection

```go
package main

import (
    "fmt"
    "github.com/vormialabs/vormia-go-core/container"
)

type UserRepository struct{}

func (r *UserRepository) GetUser(id string) string {
    return "User: " + id
}

func main() {
    // Create container
    c := container.New()
    
    // Register service
    c.Register("userRepo", func() interface{} {
        return &UserRepository{}
    })
    
    // Resolve service
    repo, _ := c.Resolve("userRepo")
    userRepo := repo.(*UserRepository)
    
    fmt.Println(userRepo.GetUser("123"))
    // Output: User: 123
}
```

### Configuration

```go
package main

import (
    "github.com/vormialabs/vormia-go-core/config"
)

func main() {
    cfg := config.New()
    cfg.Load(".env")
    
    dbHost := cfg.Get("DB_HOST")
    dbPort := cfg.Get("DB_PORT")
    
    fmt.Printf("Connecting to %s:%s\n", dbHost, dbPort)
}
```

### Logging

```go
package main

import (
    "github.com/vormialabs/vormia-go-core/logger"
)

func main() {
    log := logger.NewStdoutLogger()
    
    log.Info("Application started", map[string]interface{}{
        "version": "2.0.0",
    })
    
    log.Error("Something went wrong", err, map[string]interface{}{
        "userId": 123,
    })
}
```

### Events

```go
package main

import (
    "github.com/vormialabs/vormia-go-core/events"
)

func main() {
    dispatcher := events.NewDispatcher()
    
    // Listen to event
    dispatcher.Listen("user.created", func(payload interface{}) {
        fmt.Println("User created:", payload)
    })
    
    // Dispatch event
    dispatcher.Dispatch("user.created", map[string]string{
        "userId": "123",
        "email":  "user@example.com",
    })
}
```

### Application Lifecycle

```go
package main

import (
    "github.com/vormialabs/vormia-go-core/lifecycle"
)

func main() {
    app := lifecycle.NewApp()
    
    // Boot phase
    app.OnBoot(func() error {
        fmt.Println("Loading config...")
        fmt.Println("Connecting to database...")
        return nil
    })
    
    // Shutdown phase
    app.OnShutdown(func() error {
        fmt.Println("Closing connections...")
        return nil
    })
    
    // Run application
    app.Boot()
    defer app.Shutdown()
}
```

## Core Interfaces

### Container

```go
type ServiceContainer interface {
    Register(name string, factory func() interface{}) error
    Resolve(name string) (interface{}, error)
    Get(name string, defaultValue interface{}) interface{}
}
```

### Config

```go
type Config interface {
    Get(key string) interface{}
    Set(key string, value interface{})
    Load(path string) error
}
```

### Logger

```go
type Logger interface {
    Info(message string, context map[string]interface{})
    Error(message string, err error, context map[string]interface{})
    Debug(message string, context map[string]interface{})
}
```

### EventDispatcher

```go
type EventDispatcher interface {
    Listen(event string, callback func(payload interface{}))
    Dispatch(event string, payload interface{})
}
```

## Use Cases

**Use vormia-go-core if you need:**
- Dependency injection without external frameworks
- Simple but powerful configuration management
- Unified logging across your application
- Event-driven architecture
- Application lifecycle management
- Foundation for building larger frameworks

**Standalone usage:** Absolutely. You can use core in any Go application.

**With Vormia Framework:** This is the foundation for `vormia-go`, which adds HTTP routing, auth, validation, database, cache, and more.

## Package Structure
