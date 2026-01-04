package app

import (
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/flasS21/go-crud-backend/internal/config"
	"github.com/flasS21/go-crud-backend/internal/database/postgres"
)

type App struct {
	cfg    *config.Config
	server *Server
	db     *sql.DB
}

func New(cfg *config.Config) (*App, error) {
	db, err := postgres.New(context.Background(), cfg.DB)
	if err != nil {
		return nil, err
	}

	server := NewServer(cfg)

	return &App{
		cfg:    cfg,
		server: server,
		db:     db,
	}, nil
}

func (a *App) Run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	go func() {
		log.Println("server starting on port", a.cfg.App.Port)
		if err := a.server.Start(); err != nil {
			log.Println(err)
		}
	}()

	<-ctx.Done()
	log.Println("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	a.server.Shutdown(shutdownCtx)
	a.db.Close()

	log.Println("server stopped cleanly")
	return nil
}
