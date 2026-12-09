package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"vasko.vkedu.hw3.back/internal/httpapi"
	"vasko.vkedu.hw3.back/internal/routes"
)

func main() {
	catalog, err := routes.LoadCatalog()
	if err != nil {
		log.Fatalf("Load route catalog: %v", err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           httpapi.NewRouter(catalog),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
