package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"backend/database"
	"backend/handlers"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	store, err := database.Open(env("DIRECTORY_DB", "directory.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	if os.Getenv("SEED_DEMO") == "1" {
		if err := store.Seed(context.Background()); err != nil {
			log.Fatal(err)
		}
	}
	addr := "127.0.0.1:" + env("PORT", "8000")
	server := &http.Server{Addr: addr, Handler: handlers.NewRouter(store), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		deadline, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(deadline)
	}()
	log.Printf("Local directory API: http://%s", addr)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
