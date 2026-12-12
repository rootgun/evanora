// notifier — доставка лидов в Telegram (вехи M3–M4 плана «Доставка лидов в
// Telegram»): очередь, выборка, zip-партия и отправка документа с дайджестом
// в TELEGRAM_CHAT_ID. Секреты — только из env (.env), не из флагов.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"evanora/parser/v2/internal/notify"
)

func main() {
	configPath := flag.String("config", "config.yaml", "путь к config.yaml")
	statePath := flag.String("state", "state/notifier.db", "путь к notifier.db")
	outDir := flag.String("out", "", "каталог zip (по умолчанию <каталог state>/batches)")
	limit := flag.Int("limit", 3, "сколько лидов в партии")
	dryRun := flag.Bool("dry-run", false, "собрать zip и напечатать slugs, ничего не отправлять")
	flag.Parse()

	tg, err := senderFromEnv(*dryRun, os.Getenv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "notifier: %v\n", err)
		os.Exit(1)
	}

	opts := notify.Options{
		ConfigPath: *configPath,
		StatePath:  *statePath,
		OutDir:     *outDir,
		Limit:      *limit,
		DryRun:     *dryRun,
	}
	if tg != nil {
		opts.Sender = tg
	}
	if err := notify.Run(opts); err != nil {
		fmt.Fprintf(os.Stderr, "notifier: %v\n", err)
		os.Exit(1)
	}
}

// senderFromEnv — клиент Telegram из env: без -dry-run обязательны
// TELEGRAM_BOT_TOKEN и TELEGRAM_CHAT_ID, с -dry-run env не требуются.
func senderFromEnv(dryRun bool, getenv func(string) string) (*notify.Telegram, error) {
	if dryRun {
		return nil, nil
	}
	token := getenv("TELEGRAM_BOT_TOKEN")
	chatID := getenv("TELEGRAM_CHAT_ID")
	if token == "" {
		return nil, errors.New("не задан TELEGRAM_BOT_TOKEN (см. .env; проверка без отправки — -dry-run)")
	}
	if chatID == "" {
		return nil, errors.New("не задан TELEGRAM_CHAT_ID (см. .env; проверка без отправки — -dry-run)")
	}
	return notify.NewTelegram(token, chatID), nil
}
