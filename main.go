package main

import (
	"log"
	"net/http"
)

// NOTE: 30 days. s-maxage lets Cloudflare's edge keep the response while max-age sets the browser cache.
const cacheControl = "public, max-age=2592000, s-maxage=2592000"

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleOK)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func handleOK(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", cacheControl)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("OK"))
}
