package mcpserver

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// NewHTTPHandler builds the HTTP Gate Server ServeMux exposing Phycord endpoints:
// GET /healthz, GET /modules, POST /focus, POST /sense, POST /gate, POST /mark, GET /pending.
func NewHTTPHandler(svc Service, version string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if !requireMethod(w, r, http.MethodGet) {
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "service": "phycord", "version": version})
	})

	mux.HandleFunc("/modules", func(w http.ResponseWriter, r *http.Request) {
		if !requireMethod(w, r, http.MethodGet) {
			return
		}
		res, err := svc.ListModules(r.Context(), ModulesRequest{})
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("/focus", func(w http.ResponseWriter, r *http.Request) {
		if !requireMethod(w, r, http.MethodPost) {
			return
		}
		var req FocusRequest
		if err := decodeHTTPBody(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		res, err := svc.Focus(r.Context(), req)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("/sense", func(w http.ResponseWriter, r *http.Request) {
		if !requireMethod(w, r, http.MethodPost) {
			return
		}
		var req SenseRequest
		if err := decodeHTTPBody(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		res, err := svc.Sense(r.Context(), req)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("/gate", func(w http.ResponseWriter, r *http.Request) {
		if !requireMethod(w, r, http.MethodPost) {
			return
		}
		var req GateRequest
		if err := decodeHTTPBody(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		res, err := svc.Gate(r.Context(), req)
		if err != nil {
			writeErr(w, http.StatusUnprocessableEntity, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("/mark", func(w http.ResponseWriter, r *http.Request) {
		if !requireMethod(w, r, http.MethodPost) {
			return
		}
		var req MarkRequest
		if err := decodeHTTPBody(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		res, err := svc.Mark(r.Context(), req)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("/pending", func(w http.ResponseWriter, r *http.Request) {
		if !requireMethod(w, r, http.MethodGet) {
			return
		}
		module := strings.TrimSpace(r.URL.Query().Get("module"))
		if module == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "query parameter 'module' is required"})
			return
		}
		res, err := svc.Pending(r.Context(), PendingRequest{Module: module})
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("/navigate", func(w http.ResponseWriter, r *http.Request) {
		if !requireMethod(w, r, http.MethodPost) {
			return
		}
		var req NavigateRequest
		if err := decodeHTTPBody(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		res, err := svc.Navigate(r.Context(), req)
		if err != nil {
			writeErr(w, http.StatusUnprocessableEntity, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	// Also allow optional max_hops via query if posted without body on /sense, or keep strict POST JSON.
	_ = strconv.Itoa(0)
	return mux
}

func requireMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method != method {
		w.Header().Set("Allow", method)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return false
	}
	return true
}

func decodeHTTPBody(r *http.Request, dst any) error {
	defer r.Body.Close()
	body, err := io.ReadAll(io.LimitReader(r.Body, maxFrameBytes))
	if err != nil {
		return err
	}
	return json.Unmarshal(body, dst)
}

func writeErr(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"ok": false, "error": err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
