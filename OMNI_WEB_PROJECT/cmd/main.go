package main

import (
	"context"
	"log"
	"net/http"
	"omnistore/internal/config"
	deliveryHttp "omnistore/internal/delivery/http"
	"omnistore/internal/repository"
	"omnistore/internal/usecase"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

func initTracer() *sdktrace.TracerProvider {
	exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		log.Fatalf("failed to initialize stdouttrace exporter: %v", err)
	}
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String("omnistore"),
		)),
	)
	otel.SetTracerProvider(tp)
	return tp
}

func main() {
	log.Println("Starting OmniStore Service...")
	ctx := context.Background()

	// 1. Init OpenTelemetry
	tp := initTracer()
	defer func() {
		if err := tp.Shutdown(ctx); err != nil {
			log.Printf("Error shutting down tracer provider: %v", err)
		}
	}()

	// 2. Init Configs & Connections (Pooling)
	appConfig, err := config.InitConnections(ctx)
	if err != nil {
		log.Fatalf("Failed to init connections: %v", err)
	}

	// 3. Init Repositories
	mysqlRepo := repository.NewMySQLRepository(appConfig.MySQL)
	mongoRepo := repository.NewMongoRepository(appConfig.MongoDB)
	redisRepo := repository.NewRedisRepository(appConfig.Redis)
	elasticRepo := repository.NewElasticRepository(appConfig.Elastic)

	// 4. Init Usecase
	productUC := usecase.NewProductUsecase(mysqlRepo, redisRepo, elasticRepo, mongoRepo)

	// 5. Init HTTP Delivery
	mux := http.NewServeMux()
	deliveryHttp.NewProductHandler(mux, productUC, appConfig)

	// 6. Start Server
	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("Server listening on http://localhost:8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("HTTP server failed: %v", err)
	}
}
