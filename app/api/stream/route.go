// GET /api/stream
// Streams Server-Sent Events and stops as soon as the client disconnects.
package route

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

const MaxDuration = 30 // seconds, read statically by Next.js

func GET(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unavailable", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("X-Accel-Buffering", "no")

	words := strings.Fields("Hello from a Go Route Handler streaming inside Next.js")
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()

	for _, word := range words {
		select {
		case <-r.Context().Done():
			// Client closed the tab or aborted the fetch: stop working.
			return
		case <-ticker.C:
			if _, err := fmt.Fprintf(w, "data: %s\n\n", word); err != nil {
				return
			}
			flusher.Flush()
		}
	}
	fmt.Fprint(w, "data: [DONE]\n\n")
	flusher.Flush()
}
