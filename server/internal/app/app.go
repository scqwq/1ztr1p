package app

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/api"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/logging"
)

func Main() {
	ctx := context.Background()
	// load config from env, such as API_KEY, etc.
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config failed", slog.Any("error", err))
		os.Exit(1)
	}
	serverAddr, err := serverAddrFromArgs(cfg.ServerAddr, os.Args[1:])
	if err != nil {
		slog.Error("parse server arguments failed", slog.Any("error", err))
		os.Exit(1)
	}
	cfg.ServerAddr = serverAddr
	logger, err := logging.NewLogger(cfg.Logging)
	if err != nil {
		slog.Error("create logger failed", slog.Any("error", err))
		os.Exit(1)
	}
	// create chat agent with the config
	chatAgent, err := agent.NewEinoChatService(ctx, cfg.OpenAI)
	if err != nil {
		logger.Error("create chat agent failed", slog.Any("error", err))
		os.Exit(1)
	}
	defer func() {
		if err := chatAgent.Close(); err != nil {
			logger.Error("close chat agent failed", slog.Any("error", err))
		}
	}()

	router := api.NewRouter(chatAgent, logger)
	server := &http.Server{
		Addr:    cfg.ServerAddr,
		Handler: router,
	}

	go func() {
		logger.Info("server_listening", slog.String("addr", cfg.ServerAddr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server_stopped", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	logger.Info("shutdown_signal_received")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server_graceful_shutdown_failed", slog.Any("error", err))
	}
	logger.Info("shutdown_complete")
}

func serverAddrFromArgs(defaultAddr string, args []string) (string, error) {
	flags := flag.NewFlagSet("server", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	port := flags.Int("port", 0, "server listen port")
	if err := flags.Parse(args); err != nil {
		return "", err
	}
	if *port == 0 {
		return defaultAddr, nil
	}
	if *port < 1 || *port > 65535 {
		return "", fmt.Errorf("port must be between 1 and 65535")
	}
	return replacePort(defaultAddr, *port), nil
}

func replacePort(addr string, port int) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return ":" + strconv.Itoa(port)
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}
