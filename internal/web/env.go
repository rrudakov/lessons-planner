package web

import (
	"log/slog"
)

type env struct {
	logger   *slog.Logger
	dbPinger Pinger
	spaces   SpaceService
	students StudentService
}
