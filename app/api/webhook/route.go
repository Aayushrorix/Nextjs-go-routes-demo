// POST /api/webhook
// Verifies an HMAC-SHA256 signature over the RAW body before trusting it.
// Header: X-Signature: sha256=<hex>
package route

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"strings"
)

func POST(w http.ResponseWriter, r *http.Request) {
	// Go handlers read the process environment at runtime;
	// next.config env inlining does not apply to them.
	secret := os.Getenv("WEBHOOK_SECRET")
	if secret == "" {
		http.Error(w, "WEBHOOK_SECRET is not set", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	given, err := hex.DecodeString(strings.TrimPrefix(r.Header.Get("X-Signature"), "sha256="))
	if err != nil {
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	if !hmac.Equal(given, mac.Sum(nil)) {
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
