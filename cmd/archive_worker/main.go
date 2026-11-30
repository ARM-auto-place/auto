package main

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/ARM-auto-place/auto/internal/config"
	"github.com/ARM-auto-place/auto/internal/repo"
	archiveWorker "github.com/ARM-auto-place/auto/internal/service/archive-worker"
	"github.com/ARM-auto-place/auto/internal/storage/postgres"
	transportHttp "github.com/ARM-auto-place/auto/internal/transport/http"
	"github.com/ARM-auto-place/auto/internal/transport/jsonRPC/internalapi"
	"github.com/ARM-auto-place/auto/pkg/models"
	pollworker "github.com/ARM-auto-place/libs/pkg/worker"
	"github.com/rs/zerolog/log"
)

const (
	serviceName = "archive_worker"
)

func main() {
	cfg := config.Values()
	ctx := context.Background()
	logger := cfg.Logger().With().Str("serviceName", serviceName).Logger()
	log.Logger = logger

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGTERM, syscall.SIGINT)

	cm, err := postgres.New(logger, cfg.Postgres)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to connect to postgres")
	}
	storage := postgres.NewAutoStorage(logger, cm)
	archiveRepo := repo.NewArchiveRepo(storage)
	archiveworker := archiveWorker.NewArchiveworker(log.Logger, archiveRepo)
	ttl, err := time.ParseDuration(cfg.TickerInterval)
	if err != nil {
		logger.Fatal().Err(err).Msg("parse duration")
	}
	archiveTicker := time.NewTicker(ttl)
	worker := pollworker.NewReaderWorker[models.CarInfo, models.CarInfo](nil, pollworker.ReaderWorkerParams{
		Logger:             &logger,
		Ticker:             archiveTicker,
		BatchSize:          1,
		WorkerType:         serviceName,
		RunImmediately:     true,
		ContextTimeout:     time.Minute,
		ItemProcessTimeout: cfg.WriteTimeout,
	}, nil)
	var wg *sync.WaitGroup
	wg.Go(func() {
		logger.Info().Msgf("Start %s  worker", serviceName)
		if err := worker.Start(ctx, archiveRepo, archiveworker, archiveRepo); err != nil {
			logger.Fatal().Err(err).Msg("worker stopped by the error")
		}
	})

	health := transportHttp.NewHealthServer()
	wg.Go(func() {
		if err := health.Start(cfg.HealthBind); err != nil {
			logger.Fatal().Err(err).Msg("could not start health server")
		}
	})

	srv := internalapi.New(logger)
	wg.Go(func() {
		srv.ServeMetrics(logger, cfg.MetricsPath, cfg.MetricsBind)
	})

	<-shutdown

	newCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := worker.Stop(newCtx); err != nil {
		logger.Fatal().Err(err).Msg("could not stop expired invoice worker")
	}

	srv.Shutdown()

	wg.Wait()
}
