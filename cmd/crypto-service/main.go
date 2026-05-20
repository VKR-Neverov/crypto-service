package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/fidesy-pay/crypto-service/internal/app"
	"github.com/fidesy-pay/crypto-service/internal/config"
	"github.com/fidesy-pay/crypto-service/internal/pkg/consumers"
	crypto_facade "github.com/fidesy-pay/crypto-service/internal/pkg/crypto-facade"
	"github.com/fidesy-pay/crypto-service/internal/pkg/storage"
	"github.com/fidesy/sdk/common/grpc"
	"github.com/fidesy/sdk/common/kafka"
	"github.com/fidesy/sdk/common/logger"
	"github.com/fidesy/sdk/common/outbox_processor"
	"github.com/fidesy/sdk/common/postgres"
	sdkRedis "github.com/fidesy/sdk/common/redis"
	"github.com/redis/go-redis/v9"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGINT,
		syscall.SIGQUIT,
		syscall.SIGTERM,
	)
	defer cancel()

	err := config.Init()
	if err != nil {
		log.Fatalf("config.Init: %v", err)
	}

	server, err := grpc.NewServer(
		grpc.WithPort(os.Getenv("GRPC_PORT")),
		grpc.WithMetricsPort(os.Getenv("METRICS_PORT")),
		grpc.WithDomainNameService(ctx, "domain-name-service:10000"),
		grpc.WithGraylog("graylog:5555"),
		grpc.WithTracer("http://jaeger:14268/api/traces"),
	)
	if err != nil {
		log.Fatalf("grpc.NewServer: %v", err)
	}

	kafkaProducer, err := kafka.NewProducer(ctx, config.Get(config.KafkaBrokers).([]string))
	if err != nil {
		logger.Fatalf("kafka.NewProducer: %v", err)
	}
	defer func() {
		err = kafkaProducer.Close()
		if err != nil {
			logger.Fatalf("kafkaProducer.Close: %v", err)
		}
	}()

	pool, err := postgres.Connect(ctx, os.Getenv("PG_DSN"))
	if err != nil {
		logger.Fatalf("postgres.Connect: %v", err)
	}

	store := storage.New(pool)

	redisClient, err := sdkRedis.Connect(ctx, &redis.Options{
		Addr:     config.Get(config.RedisHost).(string),
		Password: config.Get(config.RedisPassword).(string),
		DB:       0,
	})
	if err != nil {
		logger.Fatalf("redis.Connect: %v", err)
	}

	cryptoFacade, err := crypto_facade.New(ctx, store, redisClient, kafkaProducer)
	if err != nil {
		logger.Fatalf("crypto_facade.New: %v", err)
	}
	go func() {
		if err = cryptoFacade.Err(); err != nil {
			log.Fatalf("cryptoFacade.Err: %v", err)
		}
	}()

	err = kafka.RegisterConsumer(
		ctx,
		consumers.NewInvoiceConsumer(cryptoFacade),
		config.Get(config.KafkaBrokers).([]string),
		"invoices-json",
	)
	if err != nil {
		log.Fatalf("kafka.RegisterConsumer: %v", err)
	}

	err = kafka.RegisterConsumer(
		ctx,
		consumers.NewCacheInvalidator(redisClient),
		config.Get(config.KafkaBrokers).([]string),
		"transactions-json",
	)
	if err != nil {
		log.Fatalf("kafka.RegisterConsumer: %v", err)
	}

	// Register outbox

	producer, err := kafka.NewProducer(ctx, config.Get(config.KafkaBrokers).([]string))
	if err != nil {
		logger.Fatalf("kafka.NewProducer: %v", err)
	}

	outboxProcessor := outbox_processor.New(
		"transactions",
		"transactions-json",
		pool,
		producer,
	)
	go outboxProcessor.Publish(ctx)

	impl := app.New(cryptoFacade)
	err = server.Run(ctx, impl)
	if err != nil {
		log.Fatalf("app.Run: %v", err)
	}
}
