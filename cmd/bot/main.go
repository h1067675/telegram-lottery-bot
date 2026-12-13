package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"lottery-bot/internal/config"
	"lottery-bot/internal/delivery/bot"
	httpserver "lottery-bot/internal/infrastructure/http"
	"lottery-bot/internal/infrastructure/postgres"
	"lottery-bot/internal/infrastructure/redis"
	"lottery-bot/internal/infrastructure/scheduler"
	"lottery-bot/internal/infrastructure/telegram"
	"lottery-bot/internal/modules/fulfillment"
	"lottery-bot/internal/modules/lottery"
	"lottery-bot/internal/modules/notification"
	"lottery-bot/internal/modules/spin"
	"lottery-bot/internal/modules/user"
	"lottery-bot/internal/pkg/logger"
)

func main() {
	cfg := config.MustLoad()
	log := logger.New(cfg.App.Log)

	// --- Инфраструктура ---
	db, err := postgres.New(cfg.DB, log)
	if err != nil {
		log.Error("failed to connect to postgres", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := postgres.RunMigrations(db, "./migrations"); err != nil {
		log.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}
	log.Info("migrations applied successfully")

	rdb, err := redis.New(cfg.Redis, log)
	if err != nil {
		log.Error("failed to connect to redis", "error", err)
		os.Exit(1)
	}
	defer rdb.Close()

	// --- Telegram Bot Adapter (наш чистый интерфейс) ---
	// Создаем адаптер один раз и передаем его всем модулям
	tgAdapter, err := telegram.NewTelegoAdapter(cfg.Telegram.Token, log)
	if err != nil {
		log.Error("failed to init telegram adapter", "error", err)
		os.Exit(1)
	}
	log.Info("telegram bot authorized (via telego adapter)")

	// --- Модуль User ---
	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)
	userFSM := user.NewFSM(rdb)

	// --- Модуль Lottery ---
	lotteryRepo := lottery.NewRepository(db)
	lotteryService := lottery.NewService(lotteryRepo)
	lotteryFSM := lottery.NewFSM(rdb)

	// --- User Handler (нужен lotteryService) ---
	userHandler := user.NewHandler(userService, userFSM, lotteryService, log)

	// --- Модуль Spin ---
	spinRepo := spin.NewRepository(db)

	// --- Модуль Notification ---
	notifRepo := notification.NewRepository(db)
	// Передаем tgAdapter, так как он реализует domain.TelegramBot
	notifService := notification.NewService(notifRepo, tgAdapter, log, nil)

	// Передаем notifService как реализацию SpinsDepletedNotifier
	spinService := spin.NewService(spinRepo, rdb, notifService)
	spinHandler := spin.NewHandler(spinService, log)

	// --- Модуль Fulfillment ---
	fulfillRepo := fulfillment.NewRepository(db)
	// Передаем tgAdapter в нотификатор
	fulfillNotifier := fulfillment.NewTelegramNotifier(tgAdapter, log)
	// Передаем notifService как реализацию LotteryCompletionChecker
	fulfillService := fulfillment.NewService(fulfillRepo, spinRepo, fulfillNotifier, notifService, log)
	fulfillHandler := fulfillment.NewHandler(fulfillService, log)

	// --- Модуль Lottery Handler ---
	// Передаем spinRepo и miniAppURL для чистой архитектуры
	lotteryHandler := lottery.NewHandler(lotteryService, lotteryFSM, spinRepo, notifService, cfg.Telegram.Username, cfg.MiniApp.URL, log)

	// --- Telegram Bot ---
	// Передаем адаптер и telego.Bot для цикла обновлений
	tgBot := bot.New(tgAdapter, tgAdapter.Bot(), userHandler, lotteryHandler, fulfillHandler, log)

	botCtx, cancelBot := context.WithCancel(context.Background())
	go tgBot.Start(botCtx)

	// --- Scheduler ---
	sched := scheduler.New(1*time.Minute, log)
	sched.Register(fulfillment.NewAutoConfirmJob(fulfillService, log))
	go sched.Start(botCtx)

	// --- HTTP Server ---
	srv := httpserver.New(cfg.App, cfg.MiniApp.URL, cfg.Telegram.Token, spinHandler, log)
	go srv.Start()

	// --- Graceful Shutdown ---
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cancelBot()
	srv.Shutdown(ctx)
	log.Info("shutdown complete")
}
