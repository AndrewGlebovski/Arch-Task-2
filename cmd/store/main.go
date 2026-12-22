package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"glebovski/fizbuild/internal/store"
)

func main() {
	addr := flag.String("addr", ":8081", "HTTP listen address")
	dataDir := flag.String("data", "./data/store", "directory for stored files")
	flag.Parse()

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	files, err := store.NewFileStore(*dataDir + "/files")
	if err != nil {
		slog.Error("init file store", "err", err)
		os.Exit(1)
	}

	repo := store.NewMemoryRepo()
	svc := store.NewService(repo, files)
	handler := store.NewHandler(svc)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		slog.Info("store listening", "addr", *addr, "data_dir", *dataDir)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("listen", "err", err)
			os.Exit(1)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	slog.Info("shutting down store")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown", "err", err)
	}
}
