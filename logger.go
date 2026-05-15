package logger

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Level represents the severity of a log message.
type Level int

const (
	// DebugLevel is the lowest level, used for detailed diagnostic information.
	DebugLevel Level = iota
	// InfoLevel is used for general informational messages.
	InfoLevel
	// WarnLevel is used for messages indicating potential problems.
	WarnLevel
	// ErrorLevel is used for messages indicating serious failures.
	ErrorLevel
)

// String returns the string representation of the Level.
func (l Level) String() string {
	switch l {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// Logger writes timestamped, leveled log messages to an io.Writer.
type Logger struct {
	out   io.Writer
	level Level
	mu    sync.Mutex
}

// New creates a new Logger with the given functional options.
// The default output is os.Stdout and the default level is InfoLevel.
func New(opts ...Option) *Logger {
	l := &Logger{
		out:   os.Stdout,
		level: InfoLevel,
	}
	for _, opt := range opts {
		opt(l)
	}
	return l
}

// Option configures a Logger.
type Option func(*Logger)

// WithOutput sets the destination for log messages.
func WithOutput(w io.Writer) Option {
	return func(l *Logger) {
		l.out = w
	}
}

// WithLevel sets the minimum log level. Messages below this level are discarded.
func WithLevel(level Level) Option {
	return func(l *Logger) {
		l.level = level
	}
}

func (l *Logger) log(level Level, format string, args ...interface{}) {
	if level < l.level {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().Format("2006-01-02T15:04:05.000Z07:00")
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintf(l.out, "[%s] %s: %s\n", timestamp, level, msg)
}

// Debug logs a message at DebugLevel.
func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(DebugLevel, format, args...)
}

// Info logs a message at InfoLevel.
func (l *Logger) Info(format string, args ...interface{}) {
	l.log(InfoLevel, format, args...)
}

// Warn logs a message at WarnLevel.
func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WarnLevel, format, args...)
}

// Error logs a message at ErrorLevel.
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ErrorLevel, format, args...)
}
