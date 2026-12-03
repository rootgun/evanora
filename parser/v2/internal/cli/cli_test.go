package cli

import (
	"bytes"
	"io"
	"slices"
	"strings"
	"testing"
)

// runCLI прогоняет run с буферами — тесты не пишут в реальные stdout/stderr.
func runCLI(args ...string) (code int, stdout, stderr string) {
	var out, errb bytes.Buffer
	code = run(args, &out, &errb)
	return code, out.String(), errb.String()
}

// TestRunRecomputeNeedConfig — заглушки сняты (Tasks 5/6): run/recompute
// реальные команды — без конфига ошибка открытия (код 1, exitFail).
func TestRunRecomputeNeedConfig(t *testing.T) {
	for _, cmd := range []string{"run", "recompute"} {
		t.Run(cmd, func(t *testing.T) {
			code, stdout, stderr := runCLI(cmd, "-config", "нет-такого-файла.yaml")
			if code != 1 {
				t.Fatalf("код = %d, ожидалось 1 (exitFail)", code)
			}
			if stdout != "" {
				t.Errorf("stdout должен быть пуст, получено %q", stdout)
			}
			if !strings.Contains(stderr, "config") {
				t.Errorf("в stderr нет ошибки конфига, получено %q", stderr)
			}
			if strings.Contains(stderr, "не реализовано") {
				t.Errorf("в stderr осталась заглушка: %q", stderr)
			}
		})
	}
}

// TestRealCommandsNeedConfig — export/status реализованы: без конфига
// ошибка открытия (код 1, exitFail), stderr непустой.
func TestRealCommandsNeedConfig(t *testing.T) {
	for _, cmd := range []string{"export", "status"} {
		t.Run(cmd, func(t *testing.T) {
			code, stdout, stderr := runCLI(cmd, "-config", "нет-такого-файла.yaml")
			if code != 1 {
				t.Fatalf("код = %d, ожидалось 1 (exitFail)", code)
			}
			if stdout != "" {
				t.Errorf("stdout должен быть пуст, получено %q", stdout)
			}
			if !strings.Contains(stderr, "config") {
				t.Errorf("в stderr нет ошибки конфига, получено %q", stderr)
			}
		})
	}
}

func TestUnknownCommandReturns2(t *testing.T) {
	code, stdout, stderr := runCLI("bogus")
	if code != 2 {
		t.Fatalf("код = %d, ожидалось 2", code)
	}
	if stdout != "" {
		t.Errorf("stdout должен быть пуст, получено %q", stdout)
	}
	if !strings.Contains(stderr, "использование") {
		t.Errorf("в stderr нет usage, получено %q", stderr)
	}
}

func TestNoArgsReturns2(t *testing.T) {
	code, _, stderr := runCLI()
	if code != 2 {
		t.Fatalf("код = %d, ожидалось 2", code)
	}
	if !strings.Contains(stderr, "использование") {
		t.Errorf("в stderr нет usage, получено %q", stderr)
	}
}

func TestFlagsParsed(t *testing.T) {
	code, _, stderr := runCLI("run",
		"-config", "x.yaml",
		"-run", "5",
		"-rubric", "сантехника",
		"-source", "2gis",
		"-max-pages", "3",
		"-min-reviews", "10",
	)
	if code != 1 {
		t.Fatalf("код = %d, ожидалось 1 (run реальна: несуществующий конфиг); stderr: %q", code, stderr)
	}
	if strings.Contains(stderr, "flag provided but not defined") {
		t.Errorf("флаг не распознан: %q", stderr)
	}
}

// TestSourceValues — валидация -source происходит до открытия конфига:
// все допустимые значения проходят дальше (код 1 — от несуществующего
// конфига, не usage), недопустимый не появляется.
func TestSourceValues(t *testing.T) {
	for _, src := range []string{"yandex", "2gis", "both"} {
		t.Run(src, func(t *testing.T) {
			code, _, stderr := runCLI("status", "-config", "нет-такого.yaml", "-source", src)
			if code != 1 {
				t.Fatalf("-source %s: код = %d, ожидалось 1; stderr: %q", src, code, stderr)
			}
			if strings.Contains(stderr, "недопустимый -source") {
				t.Errorf("-source %s отвергнут как недопустимый: %q", src, stderr)
			}
		})
	}
}

func TestInvalidSourceReturns2(t *testing.T) {
	code, _, stderr := runCLI("status", "-source", "google")
	if code != 2 {
		t.Fatalf("код = %d, ожидалось 2", code)
	}
	if !strings.Contains(stderr, "недопустимый -source") {
		t.Errorf("нет сообщения о недопустимом источнике, получено %q", stderr)
	}
}

func TestUnknownFlagReturns2(t *testing.T) {
	code, _, _ := runCLI("status", "-bogus")
	if code != 2 {
		t.Fatalf("код = %d, ожидалось 2", code)
	}
}

func TestRubricFlagRepeatable(t *testing.T) {
	fs, opts := newFlagSet("run", io.Discard)
	if err := fs.Parse([]string{"-rubric", "a", "-rubric", "b"}); err != nil {
		t.Fatalf("разбор флагов: %v", err)
	}
	want := stringList{"a", "b"}
	if !slices.Equal(opts.rubric, want) {
		t.Fatalf("-rubric собрал %q, ожидалось %q", opts.rubric, want)
	}
}

// TestMainWiring — Main не паникует и возвращает коды: status по
// несуществующему конфигу — 1 (exitFail), неизвестная команда — 2.
func TestMainWiring(t *testing.T) {
	if code := Main([]string{"status", "-config", "x.yaml"}); code != 1 {
		t.Fatalf("Main(status): код = %d, ожидалось 1", code)
	}
	if code := Main([]string{"bogus"}); code != 2 {
		t.Fatalf("Main(bogus): код = %d, ожидалось 2", code)
	}
}
