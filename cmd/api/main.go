package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"OrgTree/internal/infrastructure/config"
	"OrgTree/internal/infrastructure/logger"
	"OrgTree/internal/infrastructure/postgres"
	"OrgTree/internal/transport/http"
	"OrgTree/internal/transport/http/handler"
	"OrgTree/internal/usecase/department"
	"OrgTree/internal/usecase/employee"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "no .env file found: %v\n", err)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	log := logger.New(config.GetEnv("LOG_LEVEL", "info"), config.GetEnv("LOG_FORMAT", "text"))
	slog.SetDefault(log.Logger)

	log.Info("starting application", "config", cfg)

	db, err := postgres.NewGormDB(cfg)
	if err != nil {
		log.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	log.Info("database connected")

	deptRepo := postgres.NewGormDepartmentRepository()
	empRepo := postgres.NewGormEmployeeRepository()

	txMgr := postgres.NewTxManager(db)

	deptService := department.NewService(deptRepo, empRepo, txMgr, db, log)
	empService := employee.NewService(empRepo, deptRepo, txMgr, db, log)

	deptHandler := handler.NewDepartmentHandler(deptService, log)
	empHandler := handler.NewEmployeeHandler(empService, log)

	router := server.NewRouter(deptHandler, empHandler, log)

	sqlDB, err := db.DB()
	if err != nil {
		log.Error("failed to get sql.DB", "error", err)
		os.Exit(1)
	}
	if err := sqlDB.Ping(); err != nil {
		log.Error("database ping failed", "error", err)
		os.Exit(1)
	}
	log.Info("database ping successful")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           router,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	go func() {
		log.Info("starting HTTP server", "port", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("HTTP server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("server forced to shutdown", "error", err)
		os.Exit(1)
	}

	log.Info("server exited")
}
