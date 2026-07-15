package config

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// AppConfig holds all database connections
type AppConfig struct {
	MySQL   *sql.DB
	MongoDB *mongo.Client
	Redis   *redis.Client
	Elastic *elasticsearch.Client
}

// InitConnections initializes all necessary data stores with pooling configured
func InitConnections(ctx context.Context) (*AppConfig, error) {
	// 1. MySQL (Relational - Products, Users)
	// Using generic connection string for local dev
	mysqlDB, err := sql.Open("mysql", "root:@tcp(localhost:3306)/omnistore?parseTime=true")
	if err != nil {
		log.Printf("Failed to open MySQL: %v", err)
	} else {
		// Connection Pooling settings
		mysqlDB.SetMaxOpenConns(25)
		mysqlDB.SetMaxIdleConns(25)
		mysqlDB.SetConnMaxLifetime(5 * time.Minute)
		
		if err := mysqlDB.PingContext(ctx); err != nil {
			log.Printf("MySQL ping failed (is it running?): %v", err)
			mysqlDB = nil
		} else {
			log.Println("Connected to MySQL")
		}
	}

	// 2. MongoDB (NoSQL - Reviews, Logs)
	mongoOpts := options.Client().ApplyURI("mongodb://localhost:27017")
	// Connection Pooling for MongoDB
	mongoOpts.SetMaxPoolSize(50)
	mongoClient, err := mongo.Connect(ctx, mongoOpts)
	if err != nil {
		log.Printf("Failed to connect MongoDB: %v", err)
		mongoClient = nil
	} else if err := mongoClient.Ping(ctx, nil); err != nil {
		log.Printf("MongoDB ping failed: %v", err)
		mongoClient = nil
	} else {
		log.Println("Connected to MongoDB")
	}

	// 3. Redis (Cache)
	redisClient := redis.NewClient(&redis.Options{
		Addr:         "localhost:6379",
		Password:     "", // no password set
		DB:           0,  // use default DB
		PoolSize:     100, // Connection Pooling
		MinIdleConns: 10,
	})
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Printf("Redis ping failed: %v", err)
		redisClient = nil
	} else {
		log.Println("Connected to Redis")
	}

	// 4. ElasticSearch (Full-text Search)
	elasticClient, err := elasticsearch.NewDefaultClient()
	if err != nil {
		log.Printf("Failed to create ElasticSearch client: %v", err)
		elasticClient = nil
	} else if res, err := elasticClient.Info(); err != nil || res.IsError() {
		log.Printf("ElasticSearch info failed: %v", err)
		elasticClient = nil
	} else {
		log.Println("Connected to ElasticSearch")
	}

	return &AppConfig{
		MySQL:   mysqlDB,
		MongoDB: mongoClient,
		Redis:   redisClient,
		Elastic: elasticClient,
	}, nil
}
