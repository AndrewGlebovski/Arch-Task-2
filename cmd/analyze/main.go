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

	"glebovski/fizbuild/internal/analyze"
	"glebovski/fizbuild/internal/clients"
)

func main() {
	addr := flag.String("addr", ":8082", "HTTP listen address")
	storeURL := flag.String("store-url", "http://localhost:8081", "File Storing Service URL")
	flag.Parse()

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	storeClient := clients.NewStoreClient(*storeURL)
	repo := analyze.NewMemoryRepo()
	svc := analyze.NewService(repo, storeClient)
	handler := analyze.NewHandler(svc)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		slog.Info("analyze listening", "addr", *addr, "store_url", *storeURL)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("listen", "err", err)
			os.Exit(1)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	slog.Info("shutting down analyze")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown", "err", err)
	}
}
