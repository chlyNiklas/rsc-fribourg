package main

import (
	"log"
	"net/http"
	"os"

	"github.com/chlyNiklas/rsc-fribourg/internal/web"
)

// TODO: use server with graceful shutdown and sensible configs
func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, web.NewRouter()))
}
