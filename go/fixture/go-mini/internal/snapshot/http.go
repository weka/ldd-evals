package snapshot

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

// Handler serves one snapshot by the {id} path value. The client sees a
// fixed message for each outcome; only the log line carries the cause.
func Handler(store Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		sn, err := store.Get(r.Context(), id)
		switch {
		case err == nil:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(sn)
		case errors.Is(err, ErrNotFound):
			http.Error(w, "snapshot not found", http.StatusNotFound)
		case errors.Is(err, context.Canceled):
			// The client hung up: there is no one left to answer.
		default:
			log.Printf("get snapshot %s: %v", id, err)
			http.Error(w, "snapshot store unavailable", http.StatusServiceUnavailable)
		}
	}
}
