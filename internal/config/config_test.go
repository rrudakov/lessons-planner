package config_test

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/rrudakov/lessons-planner/internal/config"
)

const fakeDatabaseURL = "some-fake-url"

func lookup(env map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		val, ok := env[key]
		return val, ok
	}
}

func defaultConfig() config.Config {
	return config.Config{
		DatabaseURL:       fakeDatabaseURL,
		Port:              3005,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		LogLevel:          slog.LevelInfo,
		LogFormat:         config.LogFormatJSON,
	}
}

func TestLoad(t *testing.T) {
	testCases := []struct {
		name    string
		env     map[string]string
		want    config.Config
		errKeys []string
	}{
		{
			name:    "empty",
			errKeys: []string{"DATABASE_URL"},
		},
		{
			name: "missing database url",
			env: map[string]string{
				"PORT":                "3005",
				"READ_HEADER_TIMEOUT": "5s",
			},
			errKeys: []string{"DATABASE_URL"},
		},
		{
			name: "defaults",
			env: map[string]string{
				"DATABASE_URL": fakeDatabaseURL,
			},
			want: defaultConfig(),
		},
		{
			name: "empty database url",
			env: map[string]string{
				"DATABASE_URL": "",
			},
			errKeys: []string{"DATABASE_URL"},
		},
		{
			name: "empty port",
			env: map[string]string{
				"DATABASE_URL": fakeDatabaseURL,
				"PORT":         "",
			},
			want: defaultConfig(),
		},
		{
			name: "empty read header timeout",
			env: map[string]string{
				"DATABASE_URL":        fakeDatabaseURL,
				"READ_HEADER_TIMEOUT": "",
			},
			want: defaultConfig(),
		},
		{
			name: "empty log level",
			env: map[string]string{
				"DATABASE_URL": fakeDatabaseURL,
				"LOG_LEVEL":    "",
			},
			want: defaultConfig(),
		},
		{
			name: "empty log format",
			env: map[string]string{
				"DATABASE_URL": fakeDatabaseURL,
				"LOG_FORMAT":   "",
			},
			want: defaultConfig(),
		},
		{
			name: "unparsable port",
			env: map[string]string{
				"DATABASE_URL": fakeDatabaseURL,
				"PORT":         "invalid",
			},
			errKeys: []string{"PORT"},
		},
		{
			name: "port value too small",
			env: map[string]string{
				"DATABASE_URL": fakeDatabaseURL,
				"PORT":         "0",
			},
			errKeys: []string{"PORT"},
		},
		{
			name: "port value too large",
			env: map[string]string{
				"DATABASE_URL": fakeDatabaseURL,
				"PORT":         "65536",
			},
			errKeys: []string{"PORT"},
		},
		{
			name: "port upper boundary",
			env: map[string]string{
				"DATABASE_URL": fakeDatabaseURL,
				"PORT":         "65535",
			},
			want: func() config.Config {
				cfg := defaultConfig()
				cfg.Port = 65535
				return cfg
			}(),
		},
		{
			name: "unparsable read header timeout",
			env: map[string]string{
				"DATABASE_URL":        fakeDatabaseURL,
				"READ_HEADER_TIMEOUT": "invalid",
			},
			errKeys: []string{"READ_HEADER_TIMEOUT"},
		},
		{
			name: "invalid read header timeout value",
			env: map[string]string{
				"DATABASE_URL":        fakeDatabaseURL,
				"READ_HEADER_TIMEOUT": "0s",
			},
			errKeys: []string{"READ_HEADER_TIMEOUT"},
		},
		{
			name: "unparsable write timeout",
			env: map[string]string{
				"DATABASE_URL":  fakeDatabaseURL,
				"WRITE_TIMEOUT": "invalid",
			},
			errKeys: []string{"WRITE_TIMEOUT"},
		},
		{
			name: "invalid write timeout value",
			env: map[string]string{
				"DATABASE_URL":  fakeDatabaseURL,
				"WRITE_TIMEOUT": "0s",
			},
			errKeys: []string{"WRITE_TIMEOUT"},
		},
		{
			name: "unparsable idle timeout",
			env: map[string]string{
				"DATABASE_URL": fakeDatabaseURL,
				"IDLE_TIMEOUT": "invalid",
			},
			errKeys: []string{"IDLE_TIMEOUT"},
		},
		{
			name: "invalid idle timeout value",
			env: map[string]string{
				"DATABASE_URL": fakeDatabaseURL,
				"IDLE_TIMEOUT": "0s",
			},
			errKeys: []string{"IDLE_TIMEOUT"},
		},
		{
			name: "unparsable read timeout",
			env: map[string]string{
				"DATABASE_URL": fakeDatabaseURL,
				"READ_TIMEOUT": "invalid",
			},
			errKeys: []string{"READ_TIMEOUT"},
		},
		{
			name: "invalid read timeout value",
			env: map[string]string{
				"DATABASE_URL": fakeDatabaseURL,
				"READ_TIMEOUT": "0s",
			},
			errKeys: []string{"READ_TIMEOUT"},
		},
		{
			name: "unparsable log level",
			env: map[string]string{
				"DATABASE_URL": fakeDatabaseURL,
				"LOG_LEVEL":    "CRITICAL",
			},
			errKeys: []string{"LOG_LEVEL"},
		},
		{
			name: "unparsable log format",
			env: map[string]string{
				"DATABASE_URL": fakeDatabaseURL,
				"LOG_FORMAT":   "YAML",
			},
			errKeys: []string{"LOG_FORMAT"},
		},
		{
			name: "non-default values",
			env: map[string]string{
				"DATABASE_URL":        fakeDatabaseURL,
				"PORT":                "80",
				"READ_HEADER_TIMEOUT": "10s",
				"READ_TIMEOUT":        "20s",
				"WRITE_TIMEOUT":       "25s",
				"IDLE_TIMEOUT":        "30s",
				"LOG_LEVEL":           "debug",
				"LOG_FORMAT":          "text",
			},
			want: config.Config{
				DatabaseURL:       fakeDatabaseURL,
				Port:              80,
				ReadHeaderTimeout: 10 * time.Second,
				ReadTimeout:       20 * time.Second,
				WriteTimeout:      25 * time.Second,
				IdleTimeout:       30 * time.Second,
				LogLevel:          slog.LevelDebug,
				LogFormat:         config.LogFormatText,
			},
		},
		{
			name: "multiple errors",
			env: map[string]string{
				"DATABASE_URL":        "",
				"PORT":                "0",
				"READ_HEADER_TIMEOUT": "-5s",
			},
			errKeys: []string{"DATABASE_URL", "PORT", "READ_HEADER_TIMEOUT"},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := config.Load(lookup(tc.env))

			if len(tc.errKeys) > 0 && err == nil {
				t.Fatalf("want error, got nil with env %+v", tc.env)
			}

			if len(tc.errKeys) == 0 && err != nil {
				t.Fatalf("want no error, got %v with env %+v", err, tc.env)
			}

			for _, errKey := range tc.errKeys {
				if !strings.Contains(err.Error(), errKey) {
					t.Errorf("want error to contain %q, got %v with env %+v", errKey, err, tc.env)
				}
			}

			if got != tc.want {
				t.Errorf("got %+v, want %+v with env %+v", got, tc.want, tc.env)
			}
		})
	}
}
