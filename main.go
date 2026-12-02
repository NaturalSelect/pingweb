package main

import (
	_ "embed"
	"log"
	"net/http"
)

// NOTE: 30 days. s-maxage lets Cloudflare's edge keep the response while max-age sets the browser cache.
const cacheControl = "public, max-age=2592000, s-maxage=2592000"

//go:embed main.jpg
var mainImage []byte

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleImage)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func handleImage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", cacheControl)
	w.Header().Set("Content-Type", "image/jpeg")
	w.Write(mainImage)
}
