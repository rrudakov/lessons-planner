// Package config contains functions to load the app configuration.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

// LogFormat is an enum that holds all possible log formatting
// options.
type LogFormat int

const (
	// LogFormatJSON is a log formatting option that sets structured
	// logging to JSON output.
	LogFormatJSON LogFormat = iota
	// LogFormatText is a log formatting option that sets structured
	// logging to plain text output.  Useful for local development.
	LogFormatText
)

// String produces a string instance from LogFormat enum.
func (f LogFormat) String() string {
	switch f {
	case LogFormatJSON:
		return "JSON"
	case LogFormatText:
		return "TEXT"
	default:
		return fmt.Sprintf("LogFormat(%d)", f)
	}
}

const (
	portDefault              = 3005
	readHeaderTimeoutDefault = 5 * time.Second
	readTimeoutDefault       = 15 * time.Second
	writeTimeoutDefault      = 30 * time.Second
	idleTimeoutDefault       = 2 * time.Minute
	logFormatDefault         = LogFormatJSON
	logLevelDefault          = slog.LevelInfo
)

// Config holds the server configuration.
type Config struct {
	Port              int
	DatabaseURL       string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	LogFormat         LogFormat
	LogLevel          slog.Level
}

func parsePort(s string) (int, error) {
	parsed, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}

	if parsed < 1 || parsed > 65535 {
		return 0, errors.New("must be between 1 and 65535")
	}

	return parsed, nil
}

func parsePositiveDuration(s string) (time.Duration, error) {
	parsed, err := time.ParseDuration(s)
	if err != nil {
		return 0, err
	}

	if parsed <= 0 {
		return 0, errors.New("must be positive")
	}

	return parsed, nil
}

func parseLogFormat(s string) (LogFormat, error) {
	switch {
	case strings.EqualFold(s, "text"):
		return LogFormatText, nil
	case strings.EqualFold(s, "json"):
		return LogFormatJSON, nil
	default:
		return 0, errors.New("should be either TEXT or JSON")
	}
}

func lookupNotEmpty(lookup func(string) (string, bool), key string) (string, bool) {
	s, ok := lookup(key)
	return s, ok && s != ""
}

func lookupDuration(lookup func(string) (string, bool), key string, dst *time.Duration) error {
	s, ok := lookupNotEmpty(lookup, key)
	if !ok {
		return nil
	}

	timeout, err := parsePositiveDuration(s)
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	*dst = timeout

	return nil
}

// Load produces Config struct reading the environment variables.
// Empty strings are treated as unset and will fall back to default
// values for optional fields.  An invalid or missing required value
// is an error; all problems are reported together in a single error.
func Load(lookup func(string) (string, bool)) (Config, error) {
	cfg := Config{
		Port:              portDefault,
		ReadHeaderTimeout: readHeaderTimeoutDefault,
		ReadTimeout:       readTimeoutDefault,
		WriteTimeout:      writeTimeoutDefault,
		IdleTimeout:       idleTimeoutDefault,
		LogLevel:          logLevelDefault,
		LogFormat:         logFormatDefault,
	}
	var errs []error

	if s, ok := lookupNotEmpty(lookup, "PORT"); ok {
		if port, err := parsePort(s); err != nil {
			errs = append(errs, fmt.Errorf("PORT: %w", err))
		} else {
			cfg.Port = port
		}
	}

	if dbURL, ok := lookupNotEmpty(lookup, "DATABASE_URL"); ok {
		cfg.DatabaseURL = dbURL
	} else {
		errs = append(errs, errors.New("DATABASE_URL is not specified"))
	}

	errs = append(errs, lookupDuration(lookup, "READ_HEADER_TIMEOUT", &cfg.ReadHeaderTimeout))
	errs = append(errs, lookupDuration(lookup, "READ_TIMEOUT", &cfg.ReadTimeout))
	errs = append(errs, lookupDuration(lookup, "WRITE_TIMEOUT", &cfg.WriteTimeout))
	errs = append(errs, lookupDuration(lookup, "IDLE_TIMEOUT", &cfg.IdleTimeout))

	if s, ok := lookupNotEmpty(lookup, "LOG_LEVEL"); ok {
		var logLevel slog.Level
		if err := logLevel.UnmarshalText([]byte(s)); err != nil {
			errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
		} else {
			cfg.LogLevel = logLevel
		}
	}

	if s, ok := lookupNotEmpty(lookup, "LOG_FORMAT"); ok {
		if logFormat, err := parseLogFormat(s); err != nil {
			errs = append(errs, fmt.Errorf("LOG_FORMAT: %w", err))
		} else {
			cfg.LogFormat = logFormat
		}
	}

	if joinedErr := errors.Join(errs...); joinedErr != nil {
		return Config{}, joinedErr
	}

	return cfg, nil
}
