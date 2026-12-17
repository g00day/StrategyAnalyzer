package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"

	db "analyzer-backend/internal/adapter/db"
	dbu "analyzer-backend/internal/adapter/db/utils"

	"analyzer-backend/internal/service/handlers"
	api_keys_handlers "analyzer-backend/internal/service/handlers/api_keys_handlers"
	auth_handlers "analyzer-backend/internal/service/handlers/auth_handlers"
	strategy_handlers "analyzer-backend/internal/service/handlers/strategy_handlers"
	"analyzer-backend/internal/service/workers"

	"analyzer-backend/internal/service/middlewares"
)

// newRouter keeps HTTP route construction separate from process startup so the
// complete API surface can be exercised by unit tests without a database or a
// listening TCP socket.
func newRouter() *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", handlers.HealthCheckHandler)

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", auth_handlers.RegistrationHandler)
		r.Post("/login", auth_handlers.LoginHandler)
		r.Post("/request-password-reset", auth_handlers.RequestPasswordResetHandler)
		r.Post("/verify-otc", auth_handlers.VerifyOneTimeCodeHandler)
		r.Post("/reset-password", auth_handlers.ResetPasswordHandler)
	})

	r.Route("/strategy", func(r chi.Router) {
		r.Use(middlewares.AuthMiddleware)

		r.Post("/create", strategy_handlers.CreateStrategyHandler)
		r.Get("/{id}", strategy_handlers.ReadStrategyHandler)
		r.Put("/{id}", strategy_handlers.UpdateStrategyHandler)
		r.Delete("/{id}", strategy_handlers.DeleteStrategy)

		r.Get("/{id}/overview", strategy_handlers.ReadStrategyOverviewHandler)
		r.Get("/{id}/yield", strategy_handlers.ReadStrategyYieldHandler)
		r.Get("/{id}/risks", strategy_handlers.ReadStrategyRisksHandler)
		r.Get("/{id}/monte-karlo", strategy_handlers.ReadStrategyMonteCarloHandler)
		r.Get("/{id}/telemetry", strategy_handlers.ReadStrategyTelemetryHandler)

		// reading multiple by user id
		r.Get("/m", strategy_handlers.ReadMultiple)

		// risk rule addition & shut down
		r.Put("/{id}/risk-rule", strategy_handlers.UpsertStrategyRiskRuleHandler)
		r.Post("/{id}/shutdown", strategy_handlers.ShutdownStrategyHandler)
	})

	r.Route("/api-key", func(r chi.Router) {
		// verify api key doesn't need Bearer authorization
		r.Post("/verify", api_keys_handlers.VerifyAPIKeyHandler)

		r.Group(func(r chi.Router) {
			r.Use(middlewares.AuthMiddleware)

			r.Post("/create", api_keys_handlers.CreateAPIKeyHandler)
			r.Delete("/{id}", api_keys_handlers.DeleteAPIKeyHandler)

			// reading multiple API-keys by strategy id
			r.Get("/m", api_keys_handlers.ReadMultipleAPIKeysHandler)
		})

	})

	return r
}

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println(".env file not found; using environment variables")
	}

	fmt.Println("--- Trying to get DB connection ---")

	dbConn, err := db.GetDBConnection()
	if err != nil {
		log.Fatalf("failed to get database connection -> %v", err)
	}
	defer dbConn.Close(context.Background())
	fmt.Println("--- Successfully received DB connection ---")

	fmt.Println("--- Trying set up DB tables ---")

	err = dbu.SetUpTables(dbConn)
	if err != nil {
		log.Fatalf("Failed to connect DB: %v", err)
	}

	fmt.Println("--- All DB tables set up successfully ---")

	fmt.Println("--- Trying to set up redis ---")

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	})
	strategy_handlers.RedisClient = rdb
	defer rdb.Close()

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("failed to connect to Redis -> %v", err)
	}

	fmt.Println("--- Successfully connected to Redis ---")

	fmt.Println("--- Trying to set up background workers ---")

	api_keys_handlers.RedisClient = rdb

	workerCtx, cancelWorker := context.WithCancel(context.Background())
	defer cancelWorker()

	tradeWorker := &workers.TradeDBWorker{
		RedisClient:  rdb,
		ConsumerName: "worker-1",
	}
	go tradeWorker.Start(workerCtx)

	// periodic task that runs heavy monte-karlo simulations
	// every 30 minutes for all stategies
	mcWorker := &workers.MonteCarloWorker{
		Interval: 30 * time.Minute,
	}
	go mcWorker.Start(workerCtx)

	fmt.Println("--- Successfully set up workers ---")

	r := newRouter()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("--- starting server on :%s ---", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("server stopped: %v", err)
	}

}
