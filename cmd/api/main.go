// Mango Prep API Server
//
// This is the main entrypoint for the Mango Prep platform backend.
// It sets up the database connection, initializes all services,
// and starts the HTTP server with the chi router.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/mango-prep/mango-prep/internal/auth"
	"github.com/mango-prep/mango-prep/internal/config"
	"github.com/mango-prep/mango-prep/internal/database"
	"github.com/mango-prep/mango-prep/internal/handler"
	"github.com/mango-prep/mango-prep/internal/middleware"
	"github.com/mango-prep/mango-prep/internal/repository"
	"github.com/mango-prep/mango-prep/internal/sandbox"
	"github.com/mango-prep/mango-prep/internal/service"
	"github.com/mango-prep/mango-prep/internal/websocket"
)

const version = "0.1.0"

func main() {
	// Setup structured logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// Connect to database
	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	logger.Info("connected to database")

	// Initialize JWT manager
	jwtManager := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTAccessExpiry, cfg.JWTRefreshExpiry)

	// Initialize sandbox client
	sandboxClient := sandbox.NewClient(cfg.SandboxWorkerURL)

	// Initialize repositories
	userRepo := repository.NewUserRepository(pool)
	problemRepo := repository.NewProblemRepository(pool)
	testCaseRepo := repository.NewTestCaseRepository(pool)
	submissionRepo := repository.NewSubmissionRepository(pool)
	oaRepo := repository.NewOARepository(pool)
	mockRepo := repository.NewMockRepository(pool)

	// Initialize services
	submissionService := service.NewSubmissionService(submissionRepo, problemRepo, testCaseRepo, sandboxClient)
	oaService := service.NewOAService(oaRepo, problemRepo)
	mockService := service.NewMockService(mockRepo, problemRepo, logger)

	// Initialize WebSocket hub
	wsHub := websocket.NewHub(logger)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(userRepo, jwtManager)
	userHandler := handler.NewUserHandler(userRepo)
	problemHandler := handler.NewProblemHandler(problemRepo, testCaseRepo)
	submissionHandler := handler.NewSubmissionHandler(submissionService, submissionRepo)
	oaHandler := handler.NewOAHandler(oaService, oaRepo)
	mockHandler := handler.NewMockHandler(mockService, mockRepo, wsHub)

	// Setup router
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.Logger(logger))
	r.Use(middleware.Recovery(logger))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{cfg.FrontendURL},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Rate limiting
	rateLimiter := middleware.NewRateLimiter(100, time.Minute)
	r.Use(rateLimiter.Limit)

	// Health check
	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		handler.WriteHealthJSON(w, pool, version)
	})

	// Public routes
	r.Route("/api/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
		r.Post("/refresh", authHandler.Refresh)
	})

	// Public problem browsing
	r.Route("/api/problems", func(r chi.Router) {
		r.Get("/", problemHandler.List)
		r.Get("/{slug}", problemHandler.GetBySlug)
	})

	// Public user profiles
	r.Get("/api/users/{username}", userHandler.GetPublicProfile)
	r.Get("/api/users/{username}/stats", userHandler.GetPublicStats)

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(jwtManager))

		// Auth
		r.Get("/api/auth/me", authHandler.Me)

		// User profile
		r.Get("/api/users/me", userHandler.GetProfile)
		r.Put("/api/users/me", userHandler.UpdateProfile)
		r.Get("/api/users/me/stats", userHandler.GetStats)

		// Submissions
		r.Post("/api/submissions", submissionHandler.Submit)
		r.Post("/api/run", submissionHandler.RunCode)
		r.Get("/api/submissions", submissionHandler.ListMine)
		r.Get("/api/submissions/{id}", submissionHandler.GetByID)

		// OA Sessions
		r.Post("/api/oa/sessions", oaHandler.CreateSession)
		r.Get("/api/oa/sessions", oaHandler.ListSessions)
		r.Get("/api/oa/sessions/{id}", oaHandler.GetSession)
		r.Post("/api/oa/sessions/{id}/end", oaHandler.EndSession)

		// Mock Interviews
		r.Post("/api/mock/queue", mockHandler.JoinQueue)
		r.Delete("/api/mock/queue", mockHandler.LeaveQueue)
		r.Get("/api/mock/queue/status", mockHandler.QueueStatus)
		r.Get("/api/mock/sessions", mockHandler.ListSessions)
		r.Get("/api/mock/sessions/{id}", mockHandler.GetSession)
		r.Post("/api/mock/sessions/{id}/end", mockHandler.EndSession)
		r.Post("/api/mock/sessions/{id}/feedback", mockHandler.SubmitFeedback)

		// WebSocket
		r.Get("/api/ws/mock/{roomCode}", mockHandler.WebSocket)
	})

	// Start server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		logger.Info("server starting", "port", cfg.Port, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("forced shutdown", "error", err)
	}

	logger.Info("server stopped")
}
