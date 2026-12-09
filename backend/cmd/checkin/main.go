package main

import (
	"flag"
	"fmt"
	"os"
	"regexp"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
	"itatmisis-bot-extended/backend/internal/checkin"
)

func main() {
	id := flag.String("id", "", "идентификатор активности")
	bot := flag.String("bot", "", "имя бота без @; выдать Telegram-ссылку вместо кода")
	ttl := flag.Duration("ttl", 15*time.Minute, "срок действия кода (до 30m)")
	demo := flag.Bool("demo", false, "использовать локальный демо-ключ")
	flag.Parse()

	if !activity.ValidID(*id) || *ttl < time.Second || *ttl > checkin.MaxTTL {
		fmt.Fprintln(os.Stderr, "Укажите корректный -id и срок действия от 1s до 30m.")
		os.Exit(2)
	}
	if *bot != "" && !regexp.MustCompile(`^[A-Za-z0-9_]{5,32}$`).MatchString(*bot) {
		fmt.Fprintln(os.Stderr, "Укажите имя бота без @.")
		os.Exit(2)
	}
	secret := os.Getenv("CHECKIN_SECRET")
	if *demo {
		secret = checkin.DemoSecret
	}
	if len(secret) < 32 {
		fmt.Fprintln(os.Stderr, "Задайте CHECKIN_SECRET длиной от 32 символов.")
		os.Exit(2)
	}
	code := checkin.Issue(secret, *id, time.Now().Add(*ttl))
	if *bot != "" {
		fmt.Printf("https://t.me/%s?startapp=%s", *bot, code)
	} else {
		fmt.Print(code)
	}
}
