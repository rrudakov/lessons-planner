package web

import "net/http"

// isHTMX adds HX-Request to Vary header value and returns true if
// HX-Request header has value "true".  Call before writing the
// response.
func isHTMX(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Add("Vary", "HX-Request")
	return r.Header.Get("HX-Request") == "true"
}
