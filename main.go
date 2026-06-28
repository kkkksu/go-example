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

// currentRelease holds metadata about this build. Initialized so the startup
// version logging below has a valid value (fixes the 0.1.1 nil-deref panic).
var currentRelease = &releaseInfo{Version: "0.1.2"}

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
	log.Printf("go-example %s listening on %s", currentRelease.Version, addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
