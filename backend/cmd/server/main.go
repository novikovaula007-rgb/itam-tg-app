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
	"syscall"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
	"itatmisis-bot-extended/backend/internal/checkin"
	"itatmisis-bot-extended/backend/internal/httpapi"
	"itatmisis-bot-extended/backend/internal/notification"
	"itatmisis-bot-extended/backend/internal/profile"
	"itatmisis-bot-extended/backend/internal/support"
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

	var catalog activity.Catalog
	switch mode {
	case "demo":
		catalog = activity.Demo(time.Now())
		secret = checkin.DemoSecret
	case "telegram":
		if token == "" || len(secret) < 32 || secret == checkin.DemoSecret || !isHTTPS(publicURL) {
			return errors.New("telegram mode requires TELEGRAM_BOT_TOKEN, CHECKIN_SECRET (32+ characters) and HTTPS PUBLIC_WEBAPP_URL")
		}
		var err error
		catalog, err = activity.Load(env("CATALOG_FILE", "configs/activities.json"))
		if err != nil {
			return fmt.Errorf("load catalog: %w", err)
		}
	default:
		return errors.New("APP_MODE must be demo or telegram")
	}
	useExamples := os.Getenv("RECOMMENDATION_EXAMPLES") == "true"
	if useExamples {
		var err error
		catalog, err = activity.WithExamples(catalog, time.Now())
		if err != nil {
			return fmt.Errorf("add recommendation examples: %w", err)
		}
	}
	supportSettings := support.Settings{
		Provider: os.Getenv("SUPPORT_AI_PROVIDER"), Key: os.Getenv("SUPPORT_AI_KEY"), Model: os.Getenv("SUPPORT_AI_MODEL"),
		LocalURL: os.Getenv("SUPPORT_LOCAL_AI_URL"), PrivacyURL: os.Getenv("SUPPORT_PRIVACY_URL"),
	}
	assistant, err := support.New(catalog, mode == "demo", supportSettings)
	if err != nil {
		return err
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
	inbox, err := notification.OpenStore(filepath.Join(filepath.Dir(statePath), mode+"-notifications"))
	if err != nil {
		return fmt.Errorf("open notification store: %w", err)
	}
	supportHistory, err := support.OpenHistory(filepath.Join(filepath.Dir(statePath), mode+"-support-history"))
	if err != nil {
		return fmt.Errorf("open support history: %w", err)
	}
	references, err := profile.NewReferences(secret)
	if err != nil {
		return fmt.Errorf("initialize profile references: %w", err)
	}
	var bot *telegram.Bot
	var messenger httpapi.ProfileMessenger
	if mode == "telegram" {
		bot = telegram.NewBot(token, publicURL)
		messenger = bot
	}
	api := httpapi.New(httpapi.Config{
		Demo: mode == "demo", BotToken: token, CheckInSecret: secret, MentorshipURL: mentorshipURL,
		Support: assistant, SupportPrivacyURL: supportSettings.PrivacyURL, Profiles: profiles, RecommendationExamples: useExamples,
		SupportHistory:    supportHistory,
		ProfileReferences: references, ProfileMessenger: messenger, Inbox: inbox, Organizers: organizers,
	}, catalog, store)
	server := &http.Server{
		Addr: env("LISTEN_ADDR", "127.0.0.1:8080"), Handler: api,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if bot != nil && os.Getenv("BOT_POLLING") != "false" {
		go bot.Run(ctx)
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
