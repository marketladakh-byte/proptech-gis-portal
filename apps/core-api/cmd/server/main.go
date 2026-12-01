package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/proptech-gis/core-api/internal/config"
	"github.com/proptech-gis/core-api/internal/handler"
	"github.com/proptech-gis/core-api/internal/repository"
	"github.com/proptech-gis/core-api/internal/service"
)

func main() {
	cfg := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mem := repository.NewMemoryStore()

	var store repository.Store = mem
	var cache repository.CacheRepo = mem
	var streams repository.StreamPublisher = mem
	var pgStore *repository.PostgresStore
	var redisRepo *repository.RedisRepo
	hasPG := false
	hasRedis := false

	if cfg.DatabaseURL != "" {
		ps, err := repository.NewPostgresStore(ctx, cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("failed to connect to postgres: %v", err)
		}
		pgStore = ps
		store = ps
		hasPG = true
		defer pgStore.Close()
		log.Println("connected to PostGIS store")
	} else {
		log.Println("DATABASE_URL not set; using Cheongju/Ochang in-memory store")
	}

	if cfg.RedisURL != "" {
		rr, err := repository.NewRedisRepo(ctx, cfg.RedisURL)
		if err != nil {
			log.Fatalf("failed to connect to redis: %v", err)
		}
		redisRepo = rr
		cache = rr
		streams = rr
		hasRedis = true
		defer func() { _ = redisRepo.Close() }()
		log.Println("connected to Redis cache & streams")
	} else {
		log.Println("REDIS_URL not set; using in-memory cache & stream recorder")
	}

	svc := service.NewCoreService(store, cache, streams, cfg.PIIEncryptionKey, cfg.AIAPIURL)
	router := handler.NewRouter(svc, cfg.WebhookSecret, cfg.JWTSecret, hasPG, hasRedis)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("core-api listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
	log.Println("core-api stopped")
}
