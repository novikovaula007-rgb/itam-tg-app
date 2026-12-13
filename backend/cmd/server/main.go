package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
	"itatmisis-bot-extended/backend/internal/checkin"
	"itatmisis-bot-extended/backend/internal/httpapi"
	"itatmisis-bot-extended/backend/internal/profile"
	"itatmisis-bot-extended/backend/internal/telegram"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	mode := env("APP_MODE", "telegram")
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	secret := os.Getenv("CHECKIN_SECRET")
	publicURL := os.Getenv("PUBLIC_WEBAPP_URL")
	mentorshipURL := env("MENTORSHIP_URL", "https://itatmisis.ru/")
	if !isHTTPS(mentorshipURL) {
		return errors.New("MENTORSHIP_URL must be an HTTPS URL")
	}

	catalogPath := "configs/activities.json"
	switch mode {
	case "demo":
		secret = checkin.DemoSecret
		catalogPath = "configs/activities.example.json"
	case "telegram":
		if token == "" || len(secret) < 32 || secret == checkin.DemoSecret || !isHTTPS(publicURL) {
			return errors.New("telegram mode requires TELEGRAM_BOT_TOKEN, CHECKIN_SECRET (32+ characters) and HTTPS PUBLIC_WEBAPP_URL")
		}
	default:
		return errors.New("APP_MODE must be demo or telegram")
	}
	catalog, err := activity.Load(env("CATALOG_FILE", catalogPath))
	if err != nil {
		return fmt.Errorf("load catalog: %w", err)
	}
	statePath := env("STATE_FILE", "data/"+mode+"-progress.json")
	store, err := activity.OpenStore(statePath)
	if err != nil {
		return fmt.Errorf("open progress store: %w", err)
	}
	organizers, err := activity.OpenOrganizerStore(filepath.Join(filepath.Dir(statePath), mode+"-organizers"))
	if err != nil {
		return fmt.Errorf("open organizer store: %w", err)
	}
	profiles, err := profile.OpenStore(filepath.Join(filepath.Dir(statePath), mode+"-profiles"))
	if err != nil {
		return fmt.Errorf("open profile store: %w", err)
	}
	requests, err := httpapi.OpenMentorRequests(filepath.Join(filepath.Dir(statePath), mode+"-mentor-requests.json"))
	if err != nil {
		return fmt.Errorf("open mentor requests: %w", err)
	}
	references, err := profile.NewReferences(secret)
	if err != nil {
		return fmt.Errorf("initialize profile references: %w", err)
	}
	var adminIDs []int64
	var adminStore *httpapi.AdminStore
	catalogSnapshot := func() activity.Catalog { return catalog }
	if mode == "telegram" {
		adminIDs, err = adminTelegramIDs()
		if err != nil {
			return err
		}
		adminStore, err = httpapi.OpenAdminStore(filepath.Join(filepath.Dir(statePath), "telegram-admin.json"), catalog)
		if err != nil {
			return fmt.Errorf("open admin data: %w", err)
		}
		catalogSnapshot = adminStore.Catalog
	}
	var bot *telegram.Bot
	if mode == "telegram" {
		bot = telegram.NewBot(token, publicURL)
	}
	apiConfig := httpapi.Config{
		Demo: mode == "demo", BotToken: token, CheckInSecret: secret, MentorshipURL: mentorshipURL,
		Profiles:         profiles,
		AdminTelegramIDs: adminIDs, AdminStore: adminStore,
		ProfileReferences: references, Organizers: organizers, MentorRequests: requests,
	}
	if bot != nil {
		apiConfig.SendTelegramDocument = bot.SendDocument
	}
	api := httpapi.New(apiConfig, catalog, store)
	server := &http.Server{
		Addr: env("LISTEN_ADDR", "127.0.0.1:8080"), Handler: api,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if bot != nil && os.Getenv("BOT_POLLING") != "false" {
		go bot.Run(ctx)
		go bot.RunReminders(ctx, catalogSnapshot, store)
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			slog.Error("shutdown", "error", err)
		}
	}()
	slog.Info("ITAM API started", "address", server.Addr, "mode", mode)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func adminTelegramIDs() ([]int64, error) {
	var ids []int64
	for _, key := range []string{"ADMIN_TELEGRAM_ID", "ADMIN_TELEGRAM_IDS"} {
		value := strings.TrimSpace(os.Getenv(key))
		if value == "" {
			continue
		}
		for _, rawID := range strings.Split(value, ",") {
			id, err := strconv.ParseInt(strings.TrimSpace(rawID), 10, 64)
			if err != nil || id <= 0 {
				return nil, fmt.Errorf("%s must contain positive numeric Telegram IDs separated by commas", key)
			}
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func isHTTPS(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil
}
