// Command apoios-api serves the rules engine over HTTP for third parties who
// want to reuse it. The website does not use it: it runs the same code as
// WASM in the browser.
//
//	POST /v1/evaluate   household JSON -> response JSON
//	GET  /v1/meta       years, municipalities, benefits, last verification
//
// It is stateless and never logs request bodies.
package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/brunorwx/que-apoios-tenho/api"
	"github.com/brunorwx/que-apoios-tenho/rules/params"
)

const maxBody = 64 << 10 // 64 KiB is far more than any household needs

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()
	srv := &http.Server{
		Addr:              *addr,
		Handler:           newMux(params.MustDefault()),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s", *addr)
	log.Fatal(srv.ListenAndServe())
}

func newMux(set *params.Set) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/evaluate", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		if err != nil {
			writeJSON(w, http.StatusRequestEntityTooLarge, `{"error":"body too large"}`)
			return
		}
		out := api.EvaluateJSON(body, set)
		status := http.StatusOK
		if strings.HasPrefix(out, `{"error"`) {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, out)
	})
	mux.HandleFunc("GET /v1/meta", func(w http.ResponseWriter, _ *http.Request) {
		b, _ := json.Marshal(api.Meta(set))
		writeJSON(w, http.StatusOK, string(b))
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"ok":true}`)
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}
