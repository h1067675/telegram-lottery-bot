package httpserver

import (
	"context"
	"log/slog"
	"net/http"

	"lottery-bot/internal/config"
	"lottery-bot/internal/modules/spin"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type Server struct {
	router *chi.Mux
	server *http.Server
	log    *slog.Logger
}

func New(cfg config.AppConfig, miniAppURL string, botToken string, spinHandler *spin.Handler, log *slog.Logger) *Server {
	router := chi.NewRouter()

	// Базовые middleware
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	// CORS для Mini App
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
			miniAppURL,                    // из .env
			"https://h1067675.github.io",  // GitHub Pages (фронтенд)
			"https://h1067675.github.io/", // с слешем
			"http://localhost:5173",       // локальная разработка
			"http://localhost:4173",
		},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type", "X-Telegram-Init-Data", "X-Dev-Telegram-Id"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health check (без авторизации)
	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// API для Mini App (с Telegram-авторизацией)
	router.Route("/api", func(r chi.Router) {
		r.Use(TelegramAuthMiddleware(botToken, log))
		r.Post("/spin", spinHandler.Spin)
		r.Post("/spin/confirm", spinHandler.Confirm)
		r.Get("/sectors", spinHandler.GetSectors)
		r.Get("/spins_left", spinHandler.GetSpinsLeft)
	})

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	return &Server{
		router: router,
		server: srv,
		log:    log,
	}
}

func (s *Server) Start() {
	s.log.Info("http server listening", "port", s.server.Addr)
	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		s.log.Error("http server failed", "error", err)
	}
}

func (s *Server) Shutdown(ctx context.Context) {
	s.log.Info("shutting down http server")
	if err := s.server.Shutdown(ctx); err != nil {
		s.log.Error("http server shutdown error", "error", err)
	}
}
