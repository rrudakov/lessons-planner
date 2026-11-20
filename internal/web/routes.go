package web

import "net/http"

func (e *env) spaceRoute(mux *http.ServeMux, pattern string, handler http.HandlerFunc) {
	mux.Handle(pattern, e.withCurrentSpace(handler))
}

func (e *env) addRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", e.getHealth)
	mux.HandleFunc("GET /readyz", e.getReady)

	e.spaceRoute(mux, "GET /students", e.adaptHandler(e.getStudentsList))
	e.spaceRoute(mux, "POST /students", e.adaptHandler(e.createStudent))
	e.spaceRoute(mux, "GET /students/new", e.adaptHandler(e.getCreateStudentForm))
}
