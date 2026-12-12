// Package cli — командная строка парсера v2 (V2-SPEC §11): все четыре
// команды реализованы (Ф6): run (пайплайн §3), status, recompute, export.
package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

const (
	exitUsage = 2 // ошибка использования: неизвестная команда или флаг
)

// options — разобранные флаги командной строки.
type options struct {
	config     string
	runID      int
	rubric     stringList
	niche      string
	district   stringList
	source     string
	maxPages   int
	minReviews int
}

// stringList — повторяемый строковый флаг: каждое вхождение -rubric
// добавляется в список, значения не перезаписывают друг друга.
type stringList []string

func (l *stringList) String() string { return strings.Join(*l, ",") }

func (l *stringList) Set(v string) error {
	*l = append(*l, v)
	return nil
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

	fs, opts := newFlagSet(cmd, stderr)
	if err := fs.Parse(args[1:]); err != nil {
		return exitUsage
	}
	if opts.source != "yandex" && opts.source != "2gis" && opts.source != "both" {
		fmt.Fprintf(stderr, "недопустимый -source: %s (ожидалось yandex|2gis|both)\n", opts.source)
		usage(stderr)
		return exitUsage
	}

	a, err := openApp(opts.config)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", cmd, err)
		return exitFail
	}
	defer a.st.Close()

	// Флаги слайса прогона (-niche/-district) проверяются после openApp:
	// значения сверяются с конфигом, команда — только run.
	if cmd == "run" && !validateSlice(a, opts, stderr) {
		return exitUsage
	}

	switch cmd {
	case "export":
		return cmdExport(a, opts, stderr)
	case "status":
		return cmdStatus(a, opts, stdout, stderr)
	case "run":
		return cmdRun(a, opts, stderr)
	default: // recompute (вход проверен выше)
		return cmdRecompute(a, opts, stdout, stderr)
	}
}

// newFlagSet собирает набор флагов команды; run и тесты используют его.
func newFlagSet(cmd string, stderr io.Writer) (*flag.FlagSet, *options) {
	opts := &options{}
	fs := flag.NewFlagSet("parser-v2 "+cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { usage(stderr) }
	fs.StringVar(&opts.config, "config", "config.yaml", "путь к config.yaml")
	fs.IntVar(&opts.runID, "run", 0, "run_id (0 = последний прогон)")
	fs.Var(&opts.rubric, "rubric", "рубрики для обхода; флаг можно повторять")
	fs.StringVar(&opts.niche, "niche", "", "ниша из конфига (слайс прогона)")
	fs.Var(&opts.district, "district", "районы из конфига; флаг можно повторять")
	fs.StringVar(&opts.source, "source", "both", "источник: yandex|2gis|both")
	fs.IntVar(&opts.maxPages, "max-pages", 0, "максимум страниц на рубрику (0 = из конфига)")
	fs.IntVar(&opts.minReviews, "min-reviews", 0, "минимум отзывов (0 = из конфига)")
	return fs, opts
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "использование: parser-v2 <run|status|recompute|export> [флаги]")
	fmt.Fprintln(w, "флаги: -config PATH -run N -rubric R (можно повторять) -niche N -district D (можно повторять) -source yandex|2gis|both -max-pages N -min-reviews N")
}

// validateSlice проверяет флаги слайса прогона (-niche/-district): ниша и
// районы должны быть в конфиге, -niche несовместим с -rubric. Ошибка —
// сообщение в stderr (как у -source) и false → exitUsage.
func validateSlice(a *app, opts *options, stderr io.Writer) bool {
	if opts.niche != "" && len(opts.rubric) > 0 {
		fmt.Fprintln(stderr, "нельзя одновременно -niche и -rubric")
		usage(stderr)
		return false
	}
	if opts.niche != "" {
		if _, ok := a.cfg.Niches[opts.niche]; !ok {
			fmt.Fprintf(stderr, "неизвестная ниша: %s\n", opts.niche)
			usage(stderr)
			return false
		}
	}
	for _, d := range opts.district {
		if !slices.Contains(a.cfg.Districts, d) {
			fmt.Fprintf(stderr, "неизвестный район: %s\n", d)
			usage(stderr)
			return false
		}
	}
	return true
}
