package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/todo-service/internal/infrastructure/messaging"
	"github.com/todo-service/internal/infrastructure/repository"
	"github.com/todo-service/internal/infrastructure/storage"
	"github.com/todo-service/internal/interface/http/handler"
	fileusecase "github.com/todo-service/internal/usecase/file"
	todousecase "github.com/todo-service/internal/usecase/todo"
	"github.com/todo-service/pkg/config"
	"github.com/todo-service/pkg/database"
	rediscfg "github.com/todo-service/pkg/redis"
	s3client "github.com/todo-service/pkg/s3"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := database.NewMySQL(database.MySQLConfig{
		DSN:             cfg.MySQL.DSN,
		MaxOpenConns:    cfg.MySQL.MaxOpenConns,
		MaxIdleConns:    cfg.MySQL.MaxIdleConns,
		ConnMaxLifetime: cfg.MySQL.ConnMaxLifetime,
	})
	if err != nil {
		log.Fatalf("connect mysql: %v", err)
	}
	defer db.Close()

	redisClient, err := rediscfg.NewClient(rediscfg.Config{
		Addr: cfg.Redis.Addr,
	})
	if err != nil {
		log.Fatalf("connect redis: %v", err)
	}
	defer redisClient.Close()

	s3Cfg := s3client.Config{
		Region:   cfg.S3.Region,
		Endpoint: cfg.S3.Endpoint,
	}

	s3Cli, err := s3client.New(context.Background(), s3Cfg)
	if err != nil {
		log.Fatalf("create s3 client: %v", err)
	}

	fileStorage, err := storage.NewS3Storage(s3Cli, cfg.S3.Bucket, cfg.S3.MaxSizeBytes, cfg.S3.AllowedTypes)
	if err != nil {
		log.Fatalf("init s3 storage: %v", err)
	}

	repo, err := repository.NewMySQLTodoRepository(db)
	if err != nil {
		log.Fatalf("init repository: %v", err)
	}

	publisher, err := messaging.NewRedisStreamPublisher(redisClient, cfg.Redis.MaxLen, cfg.Redis.Approx)
	if err != nil {
		log.Fatalf("init publisher: %v", err)
	}

	uploadUseCase, err := fileusecase.NewUploadFileUseCase(fileStorage)
	if err != nil {
		log.Fatalf("init upload use case: %v", err)
	}

	createTodoUseCase, err := todousecase.NewCreateTodoUseCase(repo, publisher, cfg.Redis.Stream)
	if err != nil {
		log.Fatalf("init create todo use case: %v", err)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	if cfg.S3.MaxSizeBytes > 0 {
		r.MaxMultipartMemory = cfg.S3.MaxSizeBytes + (1 << 20)
	}

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	uploadHandler := handler.NewUploadHandler(uploadUseCase)
	uploadHandler.Register(api)

	todoHandler := handler.NewTodoHandler(createTodoUseCase)
	todoHandler.Register(api)

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to run server: %v", err)
		}
	}()

	log.Printf("server started on :%s", cfg.AppPort)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Println("server exiting")
}
