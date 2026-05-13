package app

import (
	"context"
	"log"
	"net/http"

	"github.com/aimmetal-tech/1ztrip/internal/agent"
	"github.com/aimmetal-tech/1ztrip/internal/api"
	"github.com/aimmetal-tech/1ztrip/internal/config"
)

func Main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	chatAgent, err := agent.NewEinoChatService(ctx, cfg.OpenAI)
	if err != nil {
		log.Fatalf("create chat agent: %v", err)
	}

	router := api.NewRouter(chatAgent)
	server := &http.Server{
		Addr:    cfg.ServerAddr,
		Handler: router,
	}

	log.Printf("server listening on %s", cfg.ServerAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server stopped: %v", err)
	}
}
