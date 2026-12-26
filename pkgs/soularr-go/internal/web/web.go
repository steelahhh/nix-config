package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"soularr-go/internal/state"
)

type Controller interface {
	Retry(albumID int) error
	Approve(albumID int, candidateID string) error
}

type Handler struct {
	store      *state.Store
	controller Controller
}

func New(store *state.Store, controller Controller) http.Handler {
	h := &Handler{store: store, controller: controller}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.health)
	mux.HandleFunc("GET /api/v1/albums", h.albums)
	mux.HandleFunc("POST /api/v1/albums/{id}/retry", h.retry)
	mux.HandleFunc("POST /api/v1/albums/{id}/candidates/{candidateID}/approve", h.approve)
	mux.HandleFunc("GET /{$}", h.index)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) albums(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.store.Snapshot())
}

func (h *Handler) retry(w http.ResponseWriter, r *http.Request) {
	albumID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || albumID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid album id")
		return
	}
	if err := h.controller.Retry(albumID); err != nil {
		h.controllerError(w, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (h *Handler) approve(w http.ResponseWriter, r *http.Request) {
	albumID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || albumID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid album id")
		return
	}
	candidateID := r.PathValue("candidateID")
	if candidateID == "" {
		writeError(w, http.StatusBadRequest, "invalid candidate id")
		return
	}
	if err := h.controller.Approve(albumID, candidateID); err != nil {
		h.controllerError(w, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (h *Handler) controllerError(w http.ResponseWriter, err error) {
	if errors.Is(err, state.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeError(w, http.StatusConflict, err.Error())
}

func (h *Handler) index(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprint(w, `<!doctype html>
<html><head><meta charset="utf-8"><title>soularr-go</title></head>
<body><h1>soularr-go</h1><div id="albums">Loading…</div>
<script>
fetch('/api/v1/albums').then(r => r.json()).then(rows => {
  const root = document.getElementById('albums');
  if (!rows.length) { root.textContent = 'No album activity'; return; }
  for (const row of rows) {
    const item = document.createElement('div');
    const title = document.createElement('strong');
    title.textContent = row.artistName + ' — ' + row.albumTitle + ' [' + row.state + ']';
    item.appendChild(title);
    if (row.state === 'failed' || row.state === 'review') {
      const retry = document.createElement('button');
      retry.textContent = 'Retry';
      retry.onclick = () => fetch('/api/v1/albums/' + row.albumId + '/retry', {method: 'POST'});
      item.appendChild(retry);
    }
    root.appendChild(item);
  }
}).catch(error => { document.getElementById('albums').textContent = error.message; });
</script></body></html>`)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
