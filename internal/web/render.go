package web

import (
	"bytes"
	"context"
	"net/http"

	"github.com/a-h/templ"
)

func (e *env) render(ctx context.Context, w http.ResponseWriter, component templ.Component) error {
	buf := &bytes.Buffer{}
	if err := component.Render(ctx, buf); err != nil {
		return newServerError(err, "Unable to render template")
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := buf.WriteTo(w); err != nil {
		e.logger.WarnContext(ctx, "Unable to write response", "error", err)
	}
	return nil
}
