package web

import (
	"log/slog"
)

type env struct {
	logger   *slog.Logger
	dbPinger pinger
	spaces   spacesStore
	students StudentService
}
