// GET /api/hash/go?rounds=20000
// CPU-heavy work: repeated SHA-256. Compare with /api/hash/ts.
package route

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
)

func GET(w http.ResponseWriter, r *http.Request) {
	rounds, err := strconv.Atoi(r.URL.Query().Get("rounds"))
	if err != nil || rounds < 1 || rounds > 1_000_000 {
		rounds = 20_000
	}

	sum := sha256.Sum256([]byte("rorix"))
	for i := 1; i < rounds; i++ {
		sum = sha256.Sum256(sum[:])
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"runtime": "go",
		"rounds":  rounds,
		"hash":    hex.EncodeToString(sum[:]),
	})
}
