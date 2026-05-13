package app

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aimmetal-tech/1ztrip/internal/agent"
	"github.com/aimmetal-tech/1ztrip/internal/api"
	"github.com/aimmetal-tech/1ztrip/internal/config"
)

func Main() {
	ctx := context.Background()
	// load config from env, such as API_KEY, etc.
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	// create chat agent with the config
	chatAgent, err := agent.NewEinoChatService(ctx, cfg.OpenAI)
	if err != nil {
		log.Fatalf("create chat agent: %v", err)
	}

	router := api.NewRouter(chatAgent)
	server := &http.Server{
		Addr:    cfg.ServerAddr,
		Handler: router,
	}

	go func() {
		log.Printf("server listening on %s", cfg.ServerAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server stopped: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("signal received, shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("server graceful shutdown failed: %v", err)
	}
	log.Println("shutdown complete")
}
