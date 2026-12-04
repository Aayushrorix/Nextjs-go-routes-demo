// Sibling files compile into the same package as route.go,
// so handlers can share unexported helpers like this one.
// Only route.go can declare the HTTP method functions.
package route

import (
	"encoding/json"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
