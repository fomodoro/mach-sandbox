package main

import (
	"log"
	"net/http"
	"time"

	"example.com/mach-sandbox/internal/app"
	"example.com/mach-sandbox/internal/infrastructure"
)

func main() {
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           app.NewHandler(infrastructure.DemoUnitPriceCents()),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
