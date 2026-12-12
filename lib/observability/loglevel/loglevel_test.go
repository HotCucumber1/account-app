package loglevel

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	level, err := Parse("debug")
	require.NoError(t, err)
	require.Equal(t, slog.LevelDebug, level)

	level, err = Parse("INFO")
	require.NoError(t, err)
	require.Equal(t, slog.LevelInfo, level)

	level, err = Parse("warning")
	require.NoError(t, err)
	require.Equal(t, slog.LevelWarn, level)

	level, err = Parse("error")
	require.NoError(t, err)
	require.Equal(t, slog.LevelError, level)

	level, err = Parse("")
	require.NoError(t, err)
	require.Equal(t, slog.LevelInfo, level)

	_, err = Parse("verbose")
	require.Error(t, err)
}

func TestWrapFiltersRecords(t *testing.T) {
	buffer := &bytes.Buffer{}
	base := slog.New(slog.NewJSONHandler(buffer, &slog.HandlerOptions{Level: slog.LevelDebug}))
	logger := Wrap(base, slog.LevelWarn)

	logger.Debug("debug message")
	logger.Info("info message")
	logger.Warn("warn message")
	logger.Error("error message")

	output := buffer.String()
	require.NotContains(t, output, "debug message")
	require.NotContains(t, output, "info message")
	require.Contains(t, output, "warn message")
	require.Contains(t, output, "error message")
}

func TestWrapKeepsBaseLevelBelowConfigured(t *testing.T) {
	buffer := &bytes.Buffer{}
	base := slog.New(slog.NewJSONHandler(buffer, &slog.HandlerOptions{Level: slog.LevelInfo}))
	logger := Wrap(base, slog.LevelWarn)

	logger.Debug("debug message")
	logger.Info("info message")

	require.Empty(t, buffer.String())
}
