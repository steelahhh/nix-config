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
const root = document.getElementById('albums');

function refresh() {
  fetch('/api/v1/albums').then(r => r.json()).then(render).catch(error => { root.textContent = error.message; });
}

function render(rows) {
  root.textContent = '';
  if (!rows.length) { root.textContent = 'No album activity'; return; }
  for (const row of rows) {
    const item = document.createElement('div');
    const title = document.createElement('strong');
    title.textContent = row.artistName + ' — ' + row.albumTitle + ' [' + row.state + ']';
    item.appendChild(title);
    if (row.state === 'review' && row.selected) {
      item.appendChild(reviewDetails(row.selected));
      item.appendChild(actionButton('Approve', '/api/v1/albums/' + row.albumId + '/candidates/' + encodeURIComponent(row.selected.id) + '/approve', item));
    }
    if (row.state === 'failed' || row.state === 'review') {
      item.appendChild(actionButton('Retry', '/api/v1/albums/' + row.albumId + '/retry', item));
    }
    root.appendChild(item);
  }
}

function reviewDetails(candidate) {
  const details = document.createElement('div');
  const source = document.createElement('div');
  source.textContent = candidate.username + ' — ' + candidate.folder + ' (' + candidate.files.length + ' files)';
  details.appendChild(source);
  const reasons = document.createElement('ul');
  for (const reason of candidate.reasons || []) {
    const entry = document.createElement('li');
    entry.textContent = reason;
    reasons.appendChild(entry);
  }
  details.appendChild(reasons);
  return details;
}

function actionButton(label, url, item) {
  const button = document.createElement('button');
  button.textContent = label;
  button.onclick = () => {
    button.disabled = true;
    fetch(url, {method: 'POST'}).then(response => {
      if (response.ok) { refresh(); return; }
      response.json().then(body => {
        const error = document.createElement('div');
        error.textContent = body.error || response.statusText;
        item.appendChild(error);
        button.disabled = false;
      });
    }).catch(error => {
      const message = document.createElement('div');
      message.textContent = error.message;
      item.appendChild(message);
      button.disabled = false;
    });
  };
  return button;
}

refresh();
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
