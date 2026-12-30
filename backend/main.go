package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"backend/database"
	"backend/handlers"
	"backend/publicapp"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
func run() error {
	mode := env("DIRECTORY_MODE", "local")
	var handler http.Handler
	var addr string
	if mode == "public" {
		port := os.Getenv("PORT")
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return errors.New("public mode requires a valid PORT")
		}
		cfg, err := publicapp.ValidateConfig(os.Getenv("PUBLIC_ORIGIN"), os.Getenv("PUBLIC_STATIC_DIR"))
		if err != nil {
			return err
		}
		var store *database.PublicStore
		switch env("PUBLIC_STORAGE", "sqlite") {
		case "sqlite":
			if os.Getenv("TURSO_DATABASE_URL") != "" || os.Getenv("TURSO_AUTH_TOKEN") != "" {
				return errors.New("Turso variables require explicit PUBLIC_STORAGE=turso")
			}
			data := os.Getenv("PUBLIC_DATA_DIR")
			if !filepath.IsAbs(data) {
				return errors.New("public SQLite requires an explicit absolute PUBLIC_DATA_DIR")
			}
			store, err = database.OpenPublic(filepath.Join(data, "public-demo.db"))
		case "turso":
			store, err = database.OpenTurso(os.Getenv("TURSO_DATABASE_URL"), os.Getenv("TURSO_AUTH_TOKEN"))
		default:
			return errors.New("PUBLIC_STORAGE must be sqlite or turso")
		}
		if err != nil {
			return err
		}
		defer store.Close()
		handler = publicapp.New(cfg, store)
		host := env("PUBLIC_BIND_HOST", "127.0.0.1")
		if host != "127.0.0.1" && host != "0.0.0.0" {
			return errors.New("PUBLIC_BIND_HOST must be 127.0.0.1 or 0.0.0.0")
		}
		addr = host + ":" + port
		log.Printf("Public demo service configured on port %s", port)
		return serve(addr, handler)
	}
	if mode != "local" {
		return errors.New("DIRECTORY_MODE must be local or public")
	}
	store, err := database.Open(env("DIRECTORY_DB", "directory.db"))
	if err != nil {
		return err
	}
	defer store.Close()
	if os.Getenv("SEED_DEMO") == "1" {
		if err = store.Seed(context.Background()); err != nil {
			return err
		}
	}
	addr = "127.0.0.1:" + env("PORT", "8000")
	handler = handlers.NewRouter(store)
	log.Printf("Local directory API: http://%s", addr)
	return serve(addr, handler)
}
func serve(addr string, handler http.Handler) error {
	server := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 * 1024}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		deadline, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(deadline)
	}()
	err := server.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
