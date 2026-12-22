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

	"glebovski/fizbuild/internal/clients"
	"glebovski/fizbuild/internal/gateway"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	storeURL := flag.String("store-url", "http://localhost:8081", "File Storing Service URL")
	analyzeURL := flag.String("analyze-url", "http://localhost:8082", "File Analysis Service URL")
	flag.Parse()

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	storeClient := clients.NewStoreClient(*storeURL)
	analyzeClient := clients.NewAnalyzeClient(*analyzeURL)
	orch := gateway.NewOrchestrator(storeClient, analyzeClient)
	handler := gateway.NewHandler(orch, storeClient, analyzeClient)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		slog.Info("gateway listening", "addr", *addr, "store_url", *storeURL, "analyze_url", *analyzeURL)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("listen", "err", err)
			os.Exit(1)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	slog.Info("shutting down gateway")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown", "err", err)
	}
}
