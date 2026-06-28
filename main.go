package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

// releaseInfo carries build metadata for the running service.
type releaseInfo struct {
	Version string
}

// currentRelease holds metadata about this build.
// BUG: this release added startup version logging but forgot to initialize
// currentRelease, so it stays nil and the dereference below panics on boot.
var currentRelease *releaseInfo

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ok")
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		host, _ := os.Hostname()
		fmt.Fprintf(w, "Hello from go-example on %s\n", host)
	})

	addr := ":8080"
	// Log the running release version on startup.
	log.Printf("go-example %s listening on %s", currentRelease.Version, addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
