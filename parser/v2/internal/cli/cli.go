// Package cli — командная строка парсера v2.
//
// Пока это каркас: команды разбираются и валидируются, но пайплайн появится
// в Ф3+ и вернёт код 3 («не реализовано»).
package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const (
	exitUsage = 2 // ошибка использования: неизвестная команда или флаг
	exitStub  = 3 // команда ещё не реализована (Ф3+)
)

// options — разобранные флаги командной строки.
type options struct {
	config     string
	runID      int
	rubric     string
	source     string
	maxPages   int
	minReviews int
}

// Main — точка входа CLI; возвращает код выхода процесса.
func Main(args []string) int {
	return run(args, os.Stdout, os.Stderr)
}

// run — тестируемая часть Main: потоки вывода передаются явно.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return exitUsage
	}
	cmd := args[0]
	switch cmd {
	case "run", "status", "recompute", "export":
	default:
		fmt.Fprintf(stderr, "неизвестная команда: %s\n", cmd)
		usage(stderr)
		return exitUsage
	}

	var opts options
	fs := flag.NewFlagSet("parser-v2 "+cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { usage(stderr) }
	fs.StringVar(&opts.config, "config", "config.yaml", "путь к config.yaml")
	fs.IntVar(&opts.runID, "run", 0, "run_id (0 = последний прогон)")
	fs.StringVar(&opts.rubric, "rubric", "", "рубрики через запятую")
	fs.StringVar(&opts.source, "source", "both", "источник: yandex|2gis|both")
	fs.IntVar(&opts.maxPages, "max-pages", 0, "максимум страниц на рубрику (0 = из конфига)")
	fs.IntVar(&opts.minReviews, "min-reviews", 0, "минимум отзывов (0 = из конфига)")
	if err := fs.Parse(args[1:]); err != nil {
		return exitUsage
	}
	if opts.source != "yandex" && opts.source != "2gis" && opts.source != "both" {
		fmt.Fprintf(stderr, "недопустимый -source: %s (ожидалось yandex|2gis|both)\n", opts.source)
		usage(stderr)
		return exitUsage
	}

	fmt.Fprintf(stderr, "%s: Ф3+: не реализовано\n", cmd)
	return exitStub
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "использование: parser-v2 <run|status|recompute|export> [флаги]")
	fmt.Fprintln(w, "флаги: -config PATH -run N -rubric a,b -source yandex|2gis|both -max-pages N -min-reviews N")
}
