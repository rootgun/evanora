// notifier — доставка лидов в Telegram (веха M3 плана «Доставка лидов в
// Telegram»): очередь, выборка и zip-партия. Отправки на этой вехе нет —
// запуск без -dry-run завершается ошибкой (M4 добавит Telegram).
package main

import (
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
	dryRun := flag.Bool("dry-run", false, "собрать zip, ничего не отправлять")
	flag.Parse()

	err := notify.Run(notify.Options{
		ConfigPath: *configPath,
		StatePath:  *statePath,
		OutDir:     *outDir,
		Limit:      *limit,
		DryRun:     *dryRun,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "notifier: %v\n", err)
		os.Exit(1)
	}
}
