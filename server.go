package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const port = 4340

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func methodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
		"error": "método não permitido nesta rota", "allow": allow,
	})
}

// newHandler monta as rotas. O servidor só escuta em 127.0.0.1 e a API
// só lê caminhos que a própria pessoa digita na máquina dela.
func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "rota não encontrada: " + r.URL.Path})
			return
		}
		if r.Method != http.MethodGet {
			methodNotAllowed(w, "GET")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(indexHTML))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			methodNotAllowed(w, "GET")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "ok", "app": "ARA 434 Bússola", "slogan": slogan,
			"port": port, "bind": "127.0.0.1", "offline": true,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			methodNotAllowed(w, "GET")
			return
		}
		rep, err := demoReport()
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, rep)
	})
	mux.HandleFunc("/api/scan", func(w http.ResponseWriter, r *http.Request) {
		var path, ref string
		switch r.Method {
		case http.MethodGet:
			path = r.URL.Query().Get("path")
			ref = r.URL.Query().Get("ref")
		case http.MethodPost:
			var body struct {
				Path string `json:"path"`
				Ref  string `json:"ref"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido: esperado {\"path\": \"<arquivo ou pasta>\"}"})
				return
			}
			path, ref = body.Path, body.Ref
		default:
			methodNotAllowed(w, "GET, POST")
			return
		}
		path = strings.TrimSpace(path)
		if path == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "informe o caminho: ?path=<arquivo ou pasta> ou {\"path\": \"...\"}"})
			return
		}
		if ref == "" {
			ref = time.Now().Format("2006-01-02")
		}
		rep, err := scanPath(resolveUserPath(path), path, ref)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, rep)
	})
	return mux
}

func serve() error {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	fmt.Printf("ARA 434 Bússola — %s\n", slogan)
	fmt.Printf("Carta náutica em http://%s (somente esta máquina; Ctrl+C para encerrar)\n", addr)
	srv := &http.Server{Addr: addr, Handler: newHandler()}
	err := srv.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
