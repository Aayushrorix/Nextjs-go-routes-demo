// GET  /api/items  -> list all items
// POST /api/items  -> create an item from a JSON body
package route

import (
	"encoding/json"
	"net/http"
	"strings"

	"example.com/nextjs-go-routes-demo/internal/store"
)

func GET(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, store.List())
}

func POST(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	// Limit the body to 1 MB before decoding.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "name is required"})
		return
	}
	writeJSON(w, http.StatusCreated, store.Create(name))
}
