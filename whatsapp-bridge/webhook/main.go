package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	verifyToken := os.Getenv("WHATSAPP_WEBHOOK_VERIFY_TOKEN")
	appSecret := os.Getenv("META_APP_SECRET")
	if verifyToken == "" {
		log.Fatal("WHATSAPP_WEBHOOK_VERIFY_TOKEN must be configured")
	}
	if appSecret == "" {
		log.Print("META_APP_SECRET is not set; signed webhook POSTs will be rejected")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "ok")
	})
	mux.HandleFunc("GET /webhook", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("hub.mode") != "subscribe" || !hmac.Equal([]byte(q.Get("hub.verify_token")), []byte(verifyToken)) || q.Get("hub.challenge") == "" {
			http.Error(w, "verification failed", http.StatusForbidden)
			return
		}
		_, _ = io.WriteString(w, q.Get("hub.challenge"))
	})
	mux.HandleFunc("POST /webhook", func(w http.ResponseWriter, r *http.Request) {
		if appSecret == "" {
			http.Error(w, "webhook signature verification is not configured", http.StatusServiceUnavailable)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			http.Error(w, "invalid payload", http.StatusRequestEntityTooLarge)
			return
		}
		provided := strings.TrimPrefix(r.Header.Get("X-Hub-Signature-256"), "sha256=")
		sig, err := hex.DecodeString(provided)
		if err != nil || !validSignature(body, sig, appSecret) {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}
		// Acknowledge verified notifications without logging message contents.
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "EVENT_RECEIVED")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "10000"
	}
	server := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("WhatsApp webhook listening on port %s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(fmt.Errorf("web server: %w", err))
	}
}

func validSignature(body, signature []byte, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	return hmac.Equal(signature, mac.Sum(nil))
}
