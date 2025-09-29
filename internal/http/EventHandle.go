package http

import (
	"encoding/json"
	"eth_offchain_lab/internal/dto"
	service "eth_offchain_lab/internal/service/event"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type EventHandle struct {
	svc service.EventService
}

func NewEventHandler(svc service.EventService) *EventHandle {
	return &EventHandle{svc: svc}
}

func (h *EventHandle) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var in dto.CreateEventDTO
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid json:"+err.Error(), http.StatusBadRequest)
		return
	}
	out, err := h.svc.CreateEvent(r.Context(), &in)
	if err != nil {
		http.Error(w, "Create event:"+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(out)
}

func (h *EventHandle) ListEvents(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := dto.EventFilter{
		Contract: q.Get("contract"),
		Topic0:   q.Get("topic0"),
		TxHash:   q.Get("tx_hash"),
		Limit:    20,
		Offset:   0,
		SortDesc: true,
	}
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			filter.Limit = n
		}
	}
	if v := q.Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			filter.Offset = n
		}
	}
	if v := q.Get("from_block"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			filter.FromBlock = &n
		}
	}
	if v := q.Get("to_block"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			filter.ToBlock = &n
		}
	}
	events, total, err := h.svc.ListEvents(r.Context(), filter)
	if err != nil {
		http.Error(w, "List event: "+err.Error(), http.StatusInternalServerError)
		return
	}
	resp := map[string]interface{}{
		"total":   total,
		"limit":   filter.Limit,
		"offset":  filter.Offset,
		"results": events,
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *EventHandle) GetEvent(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	ev, err := h.svc.GetEvent(r.Context(), id)
	if err != nil {
		http.Error(w, "Get event: "+err.Error(), http.StatusNotFound)
		return
	}
	_ = json.NewEncoder(w).Encode(ev)
}
func (h *EventHandle) MarkRemoved(w http.ResponseWriter, r *http.Request) {
	var in dto.MarkRemovedDTO
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	if in.BlockNumber < 0 {
		http.Error(w, "Block_number must be >= 0", http.StatusBadRequest)
		return
	}
	if in.TxHash == "" {
		http.Error(w, "Tx_Hash required", http.StatusBadRequest)
		return
	}
	if in.LogIndex < 0 {
		http.Error(w, "log_index must be > 0", http.StatusBadRequest)
		return
	}

	if err := h.svc.MarkRemoved(r.Context(), in); err != nil {
		http.Error(w, "Mark removed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":           true,
		"tx_hash":      in.TxHash,
		"block_number": in.BlockNumber,
		"log_index":    in.LogIndex,
	})
}
