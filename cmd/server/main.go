package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"vasko.vkedu.hw3.back/internal/httpapi"
	"vasko.vkedu.hw3.back/internal/mongostore"
	"vasko.vkedu.hw3.back/internal/routes"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func run() error {
	uri := env("MONGODB_URI", "mongodb://127.0.0.1:27017")
	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetTimeout(5 * time.Second))
	if err != nil {
		return fmt.Errorf("configure MongoDB: %w", err)
	}
	defer client.Disconnect(context.Background())

	store := mongostore.New(client.Database(env("MONGODB_DATABASE", "routes_api")))
	if err := initialize(client, store); err != nil {
		return err
	}
	server := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           httpapi.NewRouter(store),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Listening on %s", server.Addr)
	return server.ListenAndServe()
}

func initialize(client *mongo.Client, store *mongostore.Store) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := client.Ping(ctx, nil); err != nil {
		return fmt.Errorf("connect to MongoDB: %w", err)
	}
	catalog, err := routes.LoadCatalog()
	if err != nil {
		return fmt.Errorf("load route catalog: %w", err)
	}
	if err := store.Seed(ctx, catalog); err != nil {
		return fmt.Errorf("initialize MongoDB: %w", err)
	}
	return nil
}
