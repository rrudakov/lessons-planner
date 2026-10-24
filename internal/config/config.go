package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

type LogFormat int

const (
	LogFormatJSON LogFormat = iota
	LogFormatText
)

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
	logFormatDefault         = LogFormatJSON
	logLevelDefault          = slog.LevelInfo
)

// Config holds the server configuration.
type Config struct {
	Port              int
	DatabaseURL       string
	ReadHeaderTimeout time.Duration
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

// Load produces Config struct reading the environment variables.
// Empty strings are treated as unset and will fall back to default
// values for optional fields.  If required variable is missing
// returns a non-nil error.  An invalid or missing required value is
// an error; all problems are reported together in a single error.
func Load(lookup func(string) (string, bool)) (Config, error) {
	config := Config{
		Port:              portDefault,
		ReadHeaderTimeout: readHeaderTimeoutDefault,
		LogLevel:          logLevelDefault,
		LogFormat:         logFormatDefault,
	}
	var errs []error

	if s, ok := lookupNotEmpty(lookup, "PORT"); ok {
		if port, err := parsePort(s); err != nil {
			errs = append(errs, fmt.Errorf("PORT: %w", err))
		} else {
			config.Port = port
		}
	}

	if dbURL, ok := lookupNotEmpty(lookup, "DATABASE_URL"); ok {
		config.DatabaseURL = dbURL
	} else {
		errs = append(errs, errors.New("DATABASE_URL is not specified"))
	}

	if s, ok := lookupNotEmpty(lookup, "READ_HEADER_TIMEOUT"); ok {
		if readHeaderTimeout, err := parsePositiveDuration(s); err != nil {
			errs = append(errs, fmt.Errorf("READ_HEADER_TIMEOUT: %w", err))
		} else {
			config.ReadHeaderTimeout = readHeaderTimeout
		}
	}

	if s, ok := lookupNotEmpty(lookup, "LOG_LEVEL"); ok {
		var logLevel slog.Level
		if err := logLevel.UnmarshalText([]byte(s)); err != nil {
			errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
		} else {
			config.LogLevel = logLevel
		}
	}

	if s, ok := lookupNotEmpty(lookup, "LOG_FORMAT"); ok {
		if logFormat, err := parseLogFormat(s); err != nil {
			errs = append(errs, fmt.Errorf("LOG_FORMAT: %w", err))
		} else {
			config.LogFormat = logFormat
		}
	}

	if joinedErr := errors.Join(errs...); joinedErr != nil {
		return Config{}, joinedErr
	}

	return config, nil
}
