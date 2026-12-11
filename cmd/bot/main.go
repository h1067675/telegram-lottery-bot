package main

import (
	"context"
	"lottery-bot/internal/config"
	"lottery-bot/internal/delivery/bot"
	httpserver "lottery-bot/internal/infrastructure/http"
	"lottery-bot/internal/infrastructure/postgres"
	"lottery-bot/internal/infrastructure/redis"
	"lottery-bot/internal/infrastructure/scheduler"
	"lottery-bot/internal/modules/fulfillment"
	"lottery-bot/internal/modules/lottery"
	"lottery-bot/internal/modules/notification"
	"lottery-bot/internal/modules/spin"
	"lottery-bot/internal/modules/user"
	"lottery-bot/internal/pkg/logger"
	"os"
	"os/signal"
	"syscall"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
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

	// --- Telegram Bot API ---
	tgAPI, err := tgbotapi.NewBotAPI(cfg.Telegram.Token)
	if err != nil {
		log.Error("failed to init telegram bot api", "error", err)
		os.Exit(1)
	}
	log.Info("telegram bot authorized", "username", tgAPI.Self.UserName)

	// --- Модуль Notification (инициализируем первым, completion пока nil) ---
	notifRepo := notification.NewRepository(db)
	notifService := notification.NewService(notifRepo, tgAPI, log, nil)

	// --- Модуль User ---
	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)
	userFSM := user.NewFSM(rdb)

	// --- Модуль Lottery ---
	lotteryRepo := lottery.NewRepository(db)
	lotteryService := lottery.NewService(lotteryRepo)
	lotteryFSM := lottery.NewFSM(rdb)

	// --- Модуль Spin ---
	spinRepo := spin.NewRepository(db)
	// Передаем notifService как реализацию SpinsDepletedNotifier
	spinService := spin.NewService(spinRepo, rdb, notifService)
	spinHandler := spin.NewHandler(spinService, log)

	// --- Модуль Fulfillment ---
	fulfillRepo := fulfillment.NewRepository(db)
	fulfillNotifier := fulfillment.NewTelegramNotifier(tgAPI, log)
	// Передаем notifService как реализацию LotteryCompletionChecker
	fulfillService := fulfillment.NewService(fulfillRepo, spinRepo, fulfillNotifier, notifService, log)
	fulfillHandler := fulfillment.NewHandler(fulfillService, log)

	// --- Обновляем lotteryHandler с spinRepo ---
	lotteryHandler := lottery.NewHandler(lotteryService, lotteryFSM, spinRepo, cfg.Telegram.Username, log)

	// --- User Handler ---
	userHandler := user.NewHandler(userService, userFSM, lotteryService, log)

	// --- Telegram Bot ---
	tgBot, err := bot.NewWithAPI(cfg.Telegram.Token, tgAPI, userHandler, lotteryHandler, fulfillHandler, log)
	if err != nil {
		log.Error("failed to create telegram bot", "error", err)
		os.Exit(1)
	}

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
