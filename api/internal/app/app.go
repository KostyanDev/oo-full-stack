package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"oo-api/internal/config"
	"oo-api/internal/service"
	"oo-api/internal/storage"
	transport "oo-api/internal/transport/http"

	"github.com/gorilla/mux"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

func Run() error {
	cfg, err := config.New[config.Config]()
	if err != nil {
		return err
	}

	log := logrus.New()

	// root app context with signal handling
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	// --- init DB ---
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.DBName,
		cfg.Postgres.SSLMode,
	)

	db, err := sqlx.Open("postgres", dsn)
	if err != nil {
		return err
	}

	// optional but very recommended
	if err := db.PingContext(ctx); err != nil {
		return err
	}
	// --- init storage ---
	st := storage.New(ctx, log, db)

	// --- init service ---
	svc := service.New(ctx, log, st)

	// --- init transport ---
	handler := transport.New(ctx, log, svc)

	router := mux.NewRouter()
	transport.RegisterRoutes(router, handler)

	// --- start server ---
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.HTTPServer.Host, cfg.HTTPServer.Port),
		Handler:      router,
		ReadTimeout:  cfg.HTTPServer.ReadTimeout,
		WriteTimeout: cfg.HTTPServer.WriteTimeout,
	}

	errCh := make(chan error, 1)

	go func() {
		log.WithField("addr", server.Addr).Info("starting http server")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		// graceful shutdown
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.WithError(err).Error("http server shutdown error")
		} else {
			log.Info("http server stopped")
		}

		if closer, ok := any(st).(interface{ Close() error }); ok {
			if err := closer.Close(); err != nil {
				log.WithError(err).Error("storage close error")
			}
		}

		return nil

	case err := <-errCh:
		log.WithError(err).Error("http server crashed")
		return err
	}
}
