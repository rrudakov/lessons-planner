package web

import (
	"bytes"
	"context"
	"net/http"

	"github.com/a-h/templ"
	"github.com/rrudakov/lessons-planner/internal/view"
)

func (e *env) render(ctx context.Context, w http.ResponseWriter, component templ.Component, status int) error {
	buf := &bytes.Buffer{}
	if err := component.Render(ctx, buf); err != nil {
		return newServerError(err, "Unable to render template")
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		e.logger.WarnContext(ctx, "Unable to write response", "error", err)
	}
	return nil
}

func (e *env) renderError(ctx context.Context, w http.ResponseWriter, code int) {
	component := view.ErrorPage(code)
	if renderErr := e.render(ctx, w, component, code); renderErr != nil {
		e.logger.ErrorContext(ctx, "Unable to render error page", "error", renderErr)
		http.Error(w, http.StatusText(code), code)
	}
}
