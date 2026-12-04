// GET /api/hello
// The smallest possible Go Route Handler: returns JSON.
package route

import (
	"encoding/json"
	"net/http"
	"runtime"
)

func GET(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Hello from Go!",
		"go":      runtime.Version(),
	})
}
