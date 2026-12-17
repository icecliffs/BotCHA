// Command http-demo is a tiny net/http service showing how to issue and verify
// math captcha challenges with BotCHA. It also serves a ready-to-use login-style
// demo page at http://localhost:8080/.
//
// Run it with:
//
//	go run ./examples/http -addr :8080
//
// Then open http://localhost:8080/ in a browser. API:
//
//	GET  /api/captcha         -> {"captcha_id":"...","svg":"<svg ...>","expires_in":120}
//	POST /api/captcha/verify  -> {"captcha_id":"...","answer":"42"}
package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"time"

	botcha "github.com/icecliffs/BotCHA"
)

//go:embed index.html
var indexHTML []byte

type verifyRequest struct {
	CaptchaID string `json:"captcha_id"`
	Answer    string `json:"answer"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()

	captchas := botcha.New(botcha.Options{TTL: 2 * time.Minute})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(indexHTML)
	})
	mux.HandleFunc("GET /api/captcha", func(w http.ResponseWriter, r *http.Request) {
		challenge, err := captchas.NewChallenge()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "failed to generate captcha"})
			return
		}
		writeJSON(w, http.StatusOK, challenge)
	})
	mux.HandleFunc("POST /api/captcha/verify", func(w http.ResponseWriter, r *http.Request) {
		var payload verifyRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON"})
			return
		}
		if !captchas.Verify(payload.CaptchaID, payload.Answer) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "captcha invalid or expired"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	log.Printf("BotCHA demo: open http://localhost%s/ (listening on %s)", *addr, *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
