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

func TestStubCommandsReturn3(t *testing.T) {
	for _, cmd := range []string{"run", "status", "recompute", "export"} {
		t.Run(cmd, func(t *testing.T) {
			code, stdout, stderr := runCLI(cmd)
			if code != 3 {
				t.Fatalf("код = %d, ожидалось 3", code)
			}
			if stdout != "" {
				t.Errorf("stdout должен быть пуст, получено %q", stdout)
			}
			if !strings.Contains(stderr, "Ф3+: не реализовано") {
				t.Errorf("в stderr нет заглушки «Ф3+: не реализовано», получено %q", stderr)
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
	if code != 3 {
		t.Fatalf("код = %d, ожидалось 3; stderr: %q", code, stderr)
	}
	if strings.Contains(stderr, "flag provided but not defined") {
		t.Errorf("флаг не распознан: %q", stderr)
	}
}

func TestSourceValues(t *testing.T) {
	for _, src := range []string{"yandex", "2gis", "both"} {
		t.Run(src, func(t *testing.T) {
			code, _, stderr := runCLI("status", "-source", src)
			if code != 3 {
				t.Fatalf("-source %s: код = %d, ожидалось 3; stderr: %q", src, code, stderr)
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

// TestMainWiring — исходные кейсы из брифа: Main не паникует и возвращает коды.
func TestMainWiring(t *testing.T) {
	if code := Main([]string{"status", "-config", "x.yaml"}); code != 3 {
		t.Fatalf("Main(status): код = %d, ожидалось 3", code)
	}
	if code := Main([]string{"bogus"}); code != 2 {
		t.Fatalf("Main(bogus): код = %d, ожидалось 2", code)
	}
}
