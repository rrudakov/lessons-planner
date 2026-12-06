package web

import (
	"encoding/json/v2"
	"net/http"
)

type hxLocation struct {
	// Path is required and is url to load the response from.
	Path string `json:"path"`
	// The target to swap the response into.
	Target string `json:"target"`
}

func setHXLocation(w http.ResponseWriter, path string, target string) error {
	l := &hxLocation{Path: path, Target: target}
	b, err := json.Marshal(l)
	if err != nil {
		return err
	}
	w.Header().Set("HX-Location", string(b))
	return nil
}

// isHTMX adds HX-Request to Vary header value and returns true if
// HX-Request header has value "true".  Call before writing the
// response.
func isHTMX(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Add("Vary", "HX-Request")
	return r.Header.Get("HX-Request") == "true"
}
