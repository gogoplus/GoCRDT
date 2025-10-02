package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gogoplus/gocrdt/store"
)

type ReplicationHandler struct {
	WAL   *store.WALStore
	Apply func(store.WALEntry) error
}

func NewReplicationHandler(wal *store.WALStore, apply func(store.WALEntry) error) *ReplicationHandler {
	return &ReplicationHandler{WAL: wal, Apply: apply}
}

// POST /replicate/push?s=<since>&limit=<n>
// Body: []WALEntry
// Response: []WALEntry (our deltas since 'since')
func (h *ReplicationHandler) PushHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	sinceStr := q.Get("s")
	limitStr := q.Get("limit")
	var since uint64
	var limit int
	if sinceStr != "" {
		if v, err := strconv.ParseUint(sinceStr, 10, 64); err == nil {
			since = v
		}
	}
	if limitStr != "" {
		if v, err := strconv.Atoi(limitStr); err == nil {
			limit = v
		}
	}

	// parse incoming entries
	var incoming []store.WALEntry
	if err := json.NewDecoder(r.Body).Decode(&incoming); err == nil {
		for _, e := range incoming {
			_ = h.Apply(e) // apply should be idempotent and merge into local CRDTs
		}
	}

	// respond with our entries since 'since'
	out, err := h.WAL.ReadSince(r.Context(), since, limit)
	if err != nil {
		http.Error(w, "wal read error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}
