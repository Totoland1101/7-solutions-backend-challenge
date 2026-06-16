package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"user-management/config"
	handler "user-management/internal/adapter/handler/http"
	mongorepo "user-management/internal/adapter/repository/mongodb"
	"user-management/internal/application/service"
)

func main() {
	cfg := config.Load()

	appCtx, appCancel := context.WithCancel(context.Background())
	defer appCancel()

	// Connect MongoDB
	connCtx, connCancel := context.WithTimeout(appCtx, 10*time.Second)
	defer connCancel()

	client, err := mongo.Connect(connCtx, options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		log.Fatalf("mongodb connect: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		client.Disconnect(ctx) //nolint:errcheck
	}()

	if err := client.Ping(connCtx, nil); err != nil {
		log.Fatalf("mongodb ping: %v", err)
	}
	log.Println("connected to MongoDB")

	repo := mongorepo.NewUserRepository(client.Database(cfg.MongoDB))
	svc := service.NewUserService(repo, cfg.JWTSecret, cfg.JWTExpiry)

	// Background task: log total user count every 10 seconds
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				count, err := repo.Count(appCtx)
				if err != nil {
					log.Printf("user count error: %v", err)
				} else {
					log.Printf("total users in database: %d", count)
				}
			case <-appCtx.Done():
				return
			}
		}
	}()

	h := handler.NewUserHandler(svc)
	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: handler.SetupRouter(h, cfg.JWTSecret),
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("server listening on :%s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down...")
	appCancel()

	shutCtx, shutCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutCancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		log.Fatalf("graceful shutdown: %v", err)
	}
	log.Println("server stopped")
}
