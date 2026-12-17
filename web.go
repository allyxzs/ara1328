// web.go — local-only HTTP server on 127.0.0.1:13280 (stdlib only).
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const Porta = 13280
const Versao = "1.0.0"

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, Pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1328", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, Demo())
	})
	mux.HandleFunc("/api/explore", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var input Input
		var raw []Item
		body := json.NewDecoder(r.Body)
		if err := body.Decode(&input); err != nil || len(input.Items) == 0 {
			_ = raw
			writeJSON(w, 400, map[string]string{"error": "provide {\"items\":[...]}"})
			return
		}
		result, err := Explore(input)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, result)
	})
	return mux
}

func Serve() error {
	fmt.Printf("ARA 1328 at http://127.0.0.1:%d/\n", Porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), handler())
}
