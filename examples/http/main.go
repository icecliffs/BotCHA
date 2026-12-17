// Command http-demo is a tiny net/http service showing how to issue and verify
// math captcha challenges with mathcaptcha.
//
// Run it with:
//
//	go run ./examples/http -addr :8080
//
// Then:
//
//	curl -s localhost:8080/api/captcha | jq
//	curl -s -X POST localhost:8080/api/captcha/verify \
//	  -d '{"captcha_id":"...","answer":"42"}'
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/icecliffs/mathcaptcha"
)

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

	captchas := mathcaptcha.New(mathcaptcha.Options{TTL: 2 * time.Minute})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/captcha", func(w http.ResponseWriter, r *http.Request) {
		challenge, err := captchas.NewChallenge()
		if err != nil {
			http.Error(w, "failed to generate captcha", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"captcha_id": challenge.ID,
			"svg":        challenge.SVG,
			"expires_in": challenge.ExpiresIn,
		})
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

	log.Printf("mathcaptcha demo listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
