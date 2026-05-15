package logger_test

import (
	"bytes"
	"strings"
	"testing"

	"gocommunity.io/logger"
)

func TestLogger_Info(t *testing.T) {
	var buf bytes.Buffer
	l := logger.New(logger.WithOutput(&buf), logger.WithLevel(logger.InfoLevel))

	l.Info("hello %s", "world")

	out := buf.String()
	if !strings.Contains(out, "INFO: hello world") {
		t.Errorf("expected log to contain 'INFO: hello world', got: %s", out)
	}
}

func TestLogger_LevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	l := logger.New(logger.WithOutput(&buf), logger.WithLevel(logger.WarnLevel))

	l.Info("should not appear")
	l.Warn("should appear")

	out := buf.String()
	if strings.Contains(out, "should not appear") {
		t.Error("expected Info log to be filtered out")
	}
	if !strings.Contains(out, "should appear") {
		t.Error("expected Warn log to appear")
	}
}
