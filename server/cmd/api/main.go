package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"examprep/server/internal/config"
	"examprep/server/internal/store"
)

func main() { _ = config.LoadDotEnv(".env"); _ = config.LoadDotEnv("../.env"); ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second); defer cancel(); database, err := store.New(ctx); if err != nil { log.Fatal(err) }; defer database.Pool.Close(); origin := os.Getenv("WEB_ORIGIN"); if origin == "" { origin = "http://127.0.0.1:5173" }; handler := NewHandler(database, origin); port := os.Getenv("PORT"); if port == "" { port = "8787" }; log.Printf("ExamPrep Go API listening on http://127.0.0.1:%s", port); log.Fatal(http.ListenAndServe(":"+port, handler)) }
