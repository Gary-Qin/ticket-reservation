package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/Gary-Qin/ticket-reservation/internal/events"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		log.Fatal("REDIS_URL is not set")
	}

	// db
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("creating pool: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("connecting to postgres: %v", err)
	}
	log.Println("connected to postgres")

	// redis
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("parsing redis url: %v", err)
	}
	rdb := redis.NewClient(opts)
	defer rdb.Close()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("connecting to redis client: %v", err)
	}
	log.Println("connected to redis client")

	// handlers init
	postgresStore := events.NewPostgresLockStore(pool)
	eventsHandler := events.NewHandler(postgresStore)

	// http server routes init
	mux := http.NewServeMux()
	eventsHandler.RegisterRoutes(mux)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
