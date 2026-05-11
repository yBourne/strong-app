package main

import (
	"log"
	"net/http"

	"strong-app-api/internal/config"
)

func main() {
	cfg := config.Load()
	log.Printf("strong-app-api configured for %s", cfg.Port)
	log.Printf("server bootstrap is scaffolded; wire repository + handlers before production use")
	log.Fatal(http.ListenAndServe(":"+cfg.Port, http.NotFoundHandler()))
}
