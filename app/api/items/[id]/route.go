// GET    /api/items/:id  -> read one item
// DELETE /api/items/:id  -> delete one item
package route

import (
	"encoding/json"
	"net/http"

	"example.com/nextjs-go-routes-demo/internal/store"
)

func GET(w http.ResponseWriter, r *http.Request) {
	// r.PathValue reads the decoded [id] segment.
	item, ok := store.Get(r.PathValue("id"))
	if !ok {
		notFound(w)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(item)
}

func DELETE(w http.ResponseWriter, r *http.Request) {
	if !store.Delete(r.PathValue("id")) {
		notFound(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func notFound(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "item not found"})
}
