# logger

A simple, community-driven leveled logger for Go.

## Installation

```bash
go get gocommunity.io/logger
```

## Usage

```go
package main

import (
    "gocommunity.io/logger"
)

func main() {
    log := logger.New(logger.WithLevel(logger.DebugLevel))

    log.Debug("debug message: count=%d", 42)
    log.Info("application started")
    log.Warn("disk usage at %d%%", 85)
    log.Error("failed to connect: %s", "timeout")
}
```

## Levels

| Level | Description |
|-------|-------------|
| `DebugLevel` | Detailed diagnostic information |
| `InfoLevel`  | General informational messages |
| `WarnLevel`  | Potential problems |
| `ErrorLevel` | Serious failures |

## Options

- `WithOutput(w io.Writer)` — set the log destination
- `WithLevel(level Level)` — set the minimum log level

## License

MIT License — see [LICENSE](LICENSE).
