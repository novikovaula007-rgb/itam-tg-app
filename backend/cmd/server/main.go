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
	"syscall"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
	"itatmisis-bot-extended/backend/internal/checkin"
	"itatmisis-bot-extended/backend/internal/httpapi"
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
	statePath := env("STATE_FILE", "data/"+mode+"-progress.json")
	store, err := activity.OpenStore(statePath)
	if err != nil {
		return fmt.Errorf("open progress store: %w", err)
	}
	api := httpapi.New(httpapi.Config{
		Demo: mode == "demo", BotToken: token, CheckInSecret: secret, MentorshipURL: mentorshipURL,
	}, catalog, store)
	server := &http.Server{
		Addr: env("LISTEN_ADDR", "127.0.0.1:8080"), Handler: api,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if mode == "telegram" && os.Getenv("BOT_POLLING") != "false" {
		go telegram.NewBot(token, publicURL).Run(ctx)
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
