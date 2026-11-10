package main

import (
	"context"
	"errors"
	"fmt"
	"go-mongo-vue-extention-go/config"
	"go-mongo-vue-extention-go/repositories/answering"
	"go-mongo-vue-extention-go/router"
	"go-mongo-vue-extention-go/service"
	neurocallruntime "go-mongo-vue-extention-go/service/neurocall"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func optionalPort(name string) (int, error) {
	value := os.Getenv(name)
	if value == "" {
		return 0, nil
	}

	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("invalid %s: %q", name, value)
	}

	return port, nil
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using system environment")
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// MongoDB
	client, err := mongo.Connect(
		ctx,
		options.Client().ApplyURI(os.Getenv("MONGO_URI")),
	)
	if err != nil {
		log.Printf("Mongo connection failed: %v", err)
		return
	}

	defer func() {
		disconnectCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := client.Disconnect(disconnectCtx); err != nil {
			log.Printf("Mongo disconnect error: %v", err)
		}
	}()

	if err := client.Ping(ctx, nil); err != nil {
		log.Printf("Mongo ping failed: %v", err)
		return
	}

	config.InitMongo(client)

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		log.Println("DB_NAME is required")
		return
	}

	db := client.Database(dbName)

	if err := answering.EnsureIndexes(ctx, db); err != nil {
		log.Printf("Answering indexes failed: %v", err)
		return
	}

	// Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_ADDR"),
		Password: os.Getenv("REDIS_PASS"),
		DB:       0,
	})

	defer redisClient.Close()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Printf("Redis ping failed: %v", err)
		return
	}

	config.InitRedis(redisClient)

	// Other services
	if err := service.MinioInit(); err != nil {
		log.Printf("MinIO initialization failed: %v", err)
		return
	}

	service.WebAuthnInit()

	// NeuroCallAi configuration
	sipPort, err := optionalPort("NEUROCALL_SIP_PORT")
	if err != nil {
		log.Println(err)
		return
	}

	rtpMinPort, err := optionalPort("NEUROCALL_RTP_MIN_PORT")
	if err != nil {
		log.Println(err)
		return
	}

	rtpMaxPort, err := optionalPort("NEUROCALL_RTP_MAX_PORT")
	if err != nil {
		log.Println(err)
		return
	}

	neuroRuntime, err := neurocallruntime.New(neurocallruntime.Config{
		STTModelPath: os.Getenv("NEUROCALL_STT_MODEL"),
		ExternalIP:   os.Getenv("IP_DEFAULT"),
		Domain:       os.Getenv("NEUROCALL_DOMAIN"),
		SIPPort:      sipPort,
		RTPMinPort:   rtpMinPort,
		RTPMaxPort:   rtpMaxPort,
	})
	if err != nil {
		log.Printf("NeuroCallAi initialization failed: %v", err)
		return
	}

	// Start SIP server inside this backend process.
	if err := neuroRuntime.Start(ctx); err != nil {
		log.Printf("NeuroCallAi SIP startup failed: %v", err)
		return
	}

	log.Printf("NeuroCallAi SIP server started on UDP :%d", func() int {
		if sipPort > 0 {
			return sipPort
		}
		return 5060
	}())

	// HTTP server
	r := router.NewRouter()

	httpPort := os.Getenv("PORT")
	if httpPort == "" {
		httpPort = "8080"
	}

	httpServer := &http.Server{
		Addr:    ":" + httpPort,
		Handler: r,
	}

	httpErrors := make(chan error, 1)

	go func() {
		log.Printf("HTTP server running on :%s", httpPort)
		httpErrors <- httpServer.ListenAndServe()
	}()

	// Wait for shutdown signal or HTTP server failure.
	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received")

	case err := <-httpErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server error: %v", err)
		}
	}

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
		_ = httpServer.Close()
	}

	if err := neuroRuntime.Stop(); err != nil {
		log.Printf("NeuroCallAi shutdown error: %v", err)
	}

	log.Println("Backend shutdown completed")
}
