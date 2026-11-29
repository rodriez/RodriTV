package health

import (
	"encoding/json"
	"net/http"
	"time"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	payload := map[string]string{
		"status":    http.StatusText(http.StatusOK),
		"timestamp": time.Now().Format(time.RFC3339),
	}
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(payload)
}
