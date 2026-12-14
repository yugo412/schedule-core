package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/yugo412/schedule-core/app"
	"github.com/yugo412/schedule-core/config"
	"github.com/yugo412/schedule-core/database"
	"github.com/yugo412/schedule-core/integrations/meilisearch"
	"github.com/yugo412/schedule-core/integrations/umami"
	"github.com/yugo412/schedule-core/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.NewSqlite(cfg.DbPath)
	if err != nil {
		log.Fatal(err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	umamiClient := umami.NewClient(
		cfg.UmamiUrl,
		cfg.UmamiWebsiteId,
		cfg.UmamiUsername,
		cfg.UmamiPassword,
		logger,
	)

	var meilisearchClient *meilisearch.Client
	if cfg.MeilisearchHost != "" {
		meilisearchClient = meilisearch.NewClient(
			cfg.MeilisearchHost,
			cfg.MeilisearchSearchKey,
		)
	}

	app := &app.App{
		Config: cfg,
		DB:     db,
		Logger: logger,
		Umami:  umamiClient,

		Meilisearch: meilisearchClient,
	}

	r := router.New(app)

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("Server running on: " + cfg.AppPort)

	log.Fatal(server.ListenAndServe())
}
