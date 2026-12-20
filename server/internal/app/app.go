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
	"github.com/aimmetal-tech/1ztrip/server/internal/auth"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/database"
	"github.com/aimmetal-tech/1ztrip/server/internal/logging"
	"github.com/aimmetal-tech/1ztrip/server/internal/mapsearch"
	"github.com/aimmetal-tech/1ztrip/server/internal/usermodel"
	loopcallback "github.com/cloudwego/eino-ext/callbacks/cozeloop"
	"github.com/cloudwego/eino/callbacks"
	"github.com/coze-dev/cozeloop-go"
)

func Main() {
	ctx := context.Background()
	// load config from env, such as API_KEY, etc.
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config failed", slog.Any("error", err))
		os.Exit(1)
	}
	if len(os.Args) > 1 && os.Args[1] == "owner" {
		if err := runOwnerCommand(ctx, cfg, os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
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
	// connect to database and run migrations
	db, err := database.OpenPostgres(cfg.Database.PostgresDSN)
	if err != nil {
		logger.Error("open database failed", slog.Any("error", err))
		os.Exit(1)
	}

	redisClient, err := database.OpenRedis(ctx, cfg.Database.RedisURL)
	if err != nil {
		logger.Warn("open redis failed, continue without cache", slog.Any("error", err))
	}

	// 业务代码用 *gorm.DB，配置/底层操作才用 *sql.DB
	// 配置连接池参数 健康检查 传给第三方库时才需要DB
	sqlDB, err := db.DB()
	if err != nil {
		logger.Error("get database handle failed", slog.Any("error", err))
		os.Exit(1)
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			logger.Error("close database failed", slog.Any("error", err))
		}
	}()
	defer func() {
		if redisClient != nil {
			if err := redisClient.Close(); err != nil {
				logger.Error("close redis failed", slog.Any("error", err))
			}
		}
	}()

	userModels, err := usermodel.NewStore(db, cfg.ModelConfigEncryptionKey)
	if err != nil {
		logger.Error("initialize user model storage", slog.Any("error", err))
		os.Exit(1)
	}
	if client := startCozeLoop(cfg.CozeLoop, logger); client != nil {
		defer func() {
			flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			client.Close(flushCtx)
		}()
	}

	chatAgent, err := agent.NewEinoChatService(ctx, cfg.OpenAI, cfg.Database, cfg.Agent, cfg.DynamicSkillLoader, cfg.ExternalMCP, db, redisClient, logger, userModels)
	if err != nil {
		logger.Error("create chat agent failed", slog.Any("error", err))
		os.Exit(1)
	}
	defer func() {
		if err := chatAgent.Close(); err != nil {
			logger.Error("close chat agent failed", slog.Any("error", err))
		}
	}()

	genuiService, err := agent.NewGenuiChatService(ctx, cfg.OpenAI, db, logger, userModels)
	if err != nil {
		logger.Error("create genui chat service failed", slog.Any("error", err))
		os.Exit(1)
	}
	defer func() {
		if err := genuiService.Close(); err != nil {
			logger.Error("close genui chat service failed", slog.Any("error", err))
		}
	}()

	authService := auth.NewService(db, cfg.Auth)
	rateLimiter := database.NewRedisFixedWindowRateLimiter(redisClient)
	mapService := mapsearch.NewService(
		mapsearch.NewAMapClientProvider(cfg.Amap),
		mapsearch.NewCache(redisClient),
		logger,
	)
	router := api.NewRouterWithAgentConfig(chatAgent, authService, logger, db, rateLimiter, mapService, cfg.Agent, genuiService)
	api.RegisterAccountRoutes(router, authService, userModels, rateLimiter, logger)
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

func startCozeLoop(cfg config.CozeLoopConfig, logger *slog.Logger) cozeloop.Client {
	if !cfg.Enabled {
		return nil
	}
	if cfg.WorkspaceID == "" || cfg.APIToken == "" {
		logger.Warn("cozeloop_trace_incomplete_config", slog.String("required_env", "COZELOOP_WORKSPACE_ID, COZELOOP_API_TOKEN"))
		return nil
	}
	client, err := cozeloop.NewClient(cozeloop.WithWorkspaceID(cfg.WorkspaceID), cozeloop.WithAPIToken(cfg.APIToken))
	if err != nil {
		logger.Warn("cozeloop_trace_init_failed", slog.Any("error", err))
		return nil
	}
	callbacks.AppendGlobalHandlers(loopcallback.NewLoopHandler(client))
	logger.Info("cozeloop_trace_enabled")
	return client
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
