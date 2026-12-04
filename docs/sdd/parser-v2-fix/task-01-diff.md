## Commits
9ab34f2 feat(v2): ╨║╨░╤Ç╨║╨░╤ü ╨╝╨╛╨┤╤â╨╗╤Å ╨╕ CLI

## Stat
 parser/v2/go.mod                   |  20 +++++++
 parser/v2/go.sum                   |  24 ++++++++
 parser/v2/internal/cli/cli.go      |  75 +++++++++++++++++++++++++
 parser/v2/internal/cli/cli_test.go | 109 +++++++++++++++++++++++++++++++++++++
 parser/v2/main.go                  |  12 ++++
 5 files changed, 240 insertions(+)

## Diff
diff --git a/parser/v2/go.mod b/parser/v2/go.mod
new file mode 100644
index 0000000..f25ab06
--- /dev/null
+++ b/parser/v2/go.mod
@@ -0,0 +1,20 @@
+module evanora/parser/v2
+
+go 1.27
+
+require (
+	gopkg.in/yaml.v3 v3.0.1
+	modernc.org/sqlite v1.34.5
+)
+
+require (
+	github.com/dustin/go-humanize v1.0.1 // indirect
+	github.com/google/uuid v1.6.0 // indirect
+	github.com/mattn/go-isatty v0.0.20 // indirect
+	github.com/ncruces/go-strftime v0.1.9 // indirect
+	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
+	golang.org/x/sys v0.22.0 // indirect
+	modernc.org/libc v1.55.3 // indirect
+	modernc.org/mathutil v1.6.0 // indirect
+	modernc.org/memory v1.8.0 // indirect
+)
diff --git a/parser/v2/go.sum b/parser/v2/go.sum
new file mode 100644
index 0000000..fdcee29
--- /dev/null
+++ b/parser/v2/go.sum
@@ -0,0 +1,24 @@
+github.com/dustin/go-humanize v1.0.1 h1:GzkhY7T5VNhEkwH0PVJgjz+fX1rhBrR7pRT3mDkpeCY=
+github.com/dustin/go-humanize v1.0.1/go.mod h1:Mu1zIs6XwVuF/gI1OepvI0qD18qycQx+mFykh5fBlto=
+github.com/google/uuid v1.6.0 h1:NIvaJDMOsjHA8n1jAhLSgzrAzy1Hgr+hNrb57e+94F0=
+github.com/google/uuid v1.6.0/go.mod h1:TIyPZe4MgqvfeYDBFedMoGGpEw/LqOeaOT+nhxU+yHo=
+github.com/mattn/go-isatty v0.0.20 h1:xfD0iDuEKnDkl03q4limB+vH+GxLEtL/jb4xVJSWWEY=
+github.com/mattn/go-isatty v0.0.20/go.mod h1:W+V8PltTTMOvKvAeJH7IuucS94S2C6jfK/D7dTCTo3Y=
+github.com/ncruces/go-strftime v0.1.9 h1:bY0MQC28UADQmHmaF5dgpLmImcShSi2kHU9XLdhx/f4=
+github.com/ncruces/go-strftime v0.1.9/go.mod h1:Fwc5htZGVVkseilnfgOVb9mKy6w1naJmn9CehxcKcls=
+github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec h1:W09IVJc94icq4NjY3clb7Lk8O1qJ8BdBEF8z0ibU0rE=
+github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec/go.mod h1:qqbHyh8v60DhA7CoWK5oRCqLrMHRGoxYCSS9EjAz6Eo=
+golang.org/x/sys v0.6.0/go.mod h1:oPkhp1MJrh7nUepCBck5+mAzfO9JrbApNNgaTdGDITg=
+golang.org/x/sys v0.22.0 h1:RI27ohtqKCnwULzJLqkv897zojh5/DwS/ENaMzUOaWI=
+golang.org/x/sys v0.22.0/go.mod h1:/VUhepiaJMQUp4+oa/7Zr1D23ma6VTLIYjOOTFZPUcA=
+gopkg.in/check.v1 v0.0.0-20161208181325-20d25e280405/go.mod h1:Co6ibVJAznAaIkqp8huTwlJQCZ016jof/cbN4VW5Yz0=
+gopkg.in/yaml.v3 v3.0.1 h1:fxVm/GzAzEWqLHuvctI91KS9hhNmmWOoWu0XTYJS7CA=
+gopkg.in/yaml.v3 v3.0.1/go.mod h1:K4uyk7z7BCEPqu6E+C64Yfv1cQ7kz7rIZviUmN+EgEM=
+modernc.org/libc v1.55.3 h1:AzcW1mhlPNrRtjS5sS+eW2ISCgSOLLNyFzRh/V3Qj/U=
+modernc.org/libc v1.55.3/go.mod h1:qFXepLhz+JjFThQ4kzwzOjA/y/artDeg+pcYnY+Q83w=
+modernc.org/mathutil v1.6.0 h1:fRe9+AmYlaej+64JsEEhoWuAYBkOtQiMEU7n/XgfYi4=
+modernc.org/mathutil v1.6.0/go.mod h1:Ui5Q9q1TR2gFm0AQRqQUaBWFLAhQpCwNcuhBOSedWPo=
+modernc.org/memory v1.8.0 h1:IqGTL6eFMaDZZhEWwcREgeMXYwmW83LYW8cROZYkg+E=
+modernc.org/memory v1.8.0/go.mod h1:XPZ936zp5OMKGWPqbD3JShgd/ZoQ7899TUuQqxY+peU=
+modernc.org/sqlite v1.34.5 h1:Bb6SR13/fjp15jt70CL4f18JIN7p7dnMExd+UFnF15g=
+modernc.org/sqlite v1.34.5/go.mod h1:YLuNmX9NKs8wRNK2ko1LW1NGYcc9FkBO69JOt1AR9JE=
diff --git a/parser/v2/internal/cli/cli.go b/parser/v2/internal/cli/cli.go
new file mode 100644
index 0000000..0378f48
--- /dev/null
+++ b/parser/v2/internal/cli/cli.go
@@ -0,0 +1,75 @@
+// Package cli ΓÇö ╨║╨╛╨╝╨░╨╜╨┤╨╜╨░╤Å ╤ü╤é╤Ç╨╛╨║╨░ ╨┐╨░╤Ç╤ü╨╡╤Ç╨░ v2.
+//
+// ╨ƒ╨╛╨║╨░ ╤ì╤é╨╛ ╨║╨░╤Ç╨║╨░╤ü: ╨║╨╛╨╝╨░╨╜╨┤╤ï ╤Ç╨░╨╖╨▒╨╕╤Ç╨░╤Ä╤é╤ü╤Å ╨╕ ╨▓╨░╨╗╨╕╨┤╨╕╤Ç╤â╤Ä╤é╤ü╤Å, ╨╜╨╛ ╨┐╨░╨╣╨┐╨╗╨░╨╣╨╜ ╨┐╨╛╤Å╨▓╨╕╤é╤ü╤Å
+// ╨▓ ╨ñ3+ ╨╕ ╨▓╨╡╤Ç╨╜╤æ╤é ╨║╨╛╨┤ 3 (┬½╨╜╨╡ ╤Ç╨╡╨░╨╗╨╕╨╖╨╛╨▓╨░╨╜╨╛┬╗).
+package cli
+
+import (
+	"flag"
+	"fmt"
+	"io"
+	"os"
+)
+
+const (
+	exitUsage = 2 // ╨╛╤ê╨╕╨▒╨║╨░ ╨╕╤ü╨┐╨╛╨╗╤î╨╖╨╛╨▓╨░╨╜╨╕╤Å: ╨╜╨╡╨╕╨╖╨▓╨╡╤ü╤é╨╜╨░╤Å ╨║╨╛╨╝╨░╨╜╨┤╨░ ╨╕╨╗╨╕ ╤ä╨╗╨░╨│
+	exitStub  = 3 // ╨║╨╛╨╝╨░╨╜╨┤╨░ ╨╡╤ë╤æ ╨╜╨╡ ╤Ç╨╡╨░╨╗╨╕╨╖╨╛╨▓╨░╨╜╨░ (╨ñ3+)
+)
+
+// options ΓÇö ╤Ç╨░╨╖╨╛╨▒╤Ç╨░╨╜╨╜╤ï╨╡ ╤ä╨╗╨░╨│╨╕ ╨║╨╛╨╝╨░╨╜╨┤╨╜╨╛╨╣ ╤ü╤é╤Ç╨╛╨║╨╕.
+type options struct {
+	config     string
+	runID      int
+	rubric     string
+	source     string
+	maxPages   int
+	minReviews int
+}
+
+// Main ΓÇö ╤é╨╛╤ç╨║╨░ ╨▓╤à╨╛╨┤╨░ CLI; ╨▓╨╛╨╖╨▓╤Ç╨░╤ë╨░╨╡╤é ╨║╨╛╨┤ ╨▓╤ï╤à╨╛╨┤╨░ ╨┐╤Ç╨╛╤å╨╡╤ü╤ü╨░.
+func Main(args []string) int {
+	return run(args, os.Stdout, os.Stderr)
+}
+
+// run ΓÇö ╤é╨╡╤ü╤é╨╕╤Ç╤â╨╡╨╝╨░╤Å ╤ç╨░╤ü╤é╤î Main: ╨┐╨╛╤é╨╛╨║╨╕ ╨▓╤ï╨▓╨╛╨┤╨░ ╨┐╨╡╤Ç╨╡╨┤╨░╤Ä╤é╤ü╤Å ╤Å╨▓╨╜╨╛.
+func run(args []string, stdout, stderr io.Writer) int {
+	if len(args) == 0 {
+		usage(stderr)
+		return exitUsage
+	}
+	cmd := args[0]
+	switch cmd {
+	case "run", "status", "recompute", "export":
+	default:
+		fmt.Fprintf(stderr, "╨╜╨╡╨╕╨╖╨▓╨╡╤ü╤é╨╜╨░╤Å ╨║╨╛╨╝╨░╨╜╨┤╨░: %s\n", cmd)
+		usage(stderr)
+		return exitUsage
+	}
+
+	var opts options
+	fs := flag.NewFlagSet("parser-v2 "+cmd, flag.ContinueOnError)
+	fs.SetOutput(stderr)
+	fs.Usage = func() { usage(stderr) }
+	fs.StringVar(&opts.config, "config", "config.yaml", "╨┐╤â╤é╤î ╨║ config.yaml")
+	fs.IntVar(&opts.runID, "run", 0, "run_id (0 = ╨┐╨╛╤ü╨╗╨╡╨┤╨╜╨╕╨╣ ╨┐╤Ç╨╛╨│╨╛╨╜)")
+	fs.StringVar(&opts.rubric, "rubric", "", "╤Ç╤â╨▒╤Ç╨╕╨║╨╕ ╤ç╨╡╤Ç╨╡╨╖ ╨╖╨░╨┐╤Å╤é╤â╤Ä")
+	fs.StringVar(&opts.source, "source", "both", "╨╕╤ü╤é╨╛╤ç╨╜╨╕╨║: yandex|2gis|both")
+	fs.IntVar(&opts.maxPages, "max-pages", 0, "╨╝╨░╨║╤ü╨╕╨╝╤â╨╝ ╤ü╤é╤Ç╨░╨╜╨╕╤å ╨╜╨░ ╤Ç╤â╨▒╤Ç╨╕╨║╤â (0 = ╨╕╨╖ ╨║╨╛╨╜╤ä╨╕╨│╨░)")
+	fs.IntVar(&opts.minReviews, "min-reviews", 0, "╨╝╨╕╨╜╨╕╨╝╤â╨╝ ╨╛╤é╨╖╤ï╨▓╨╛╨▓ (0 = ╨╕╨╖ ╨║╨╛╨╜╤ä╨╕╨│╨░)")
+	if err := fs.Parse(args[1:]); err != nil {
+		return exitUsage
+	}
+	if opts.source != "yandex" && opts.source != "2gis" && opts.source != "both" {
+		fmt.Fprintf(stderr, "╨╜╨╡╨┤╨╛╨┐╤â╤ü╤é╨╕╨╝╤ï╨╣ -source: %s (╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î yandex|2gis|both)\n", opts.source)
+		usage(stderr)
+		return exitUsage
+	}
+
+	fmt.Fprintf(stderr, "%s: ╨ñ3+: ╨╜╨╡ ╤Ç╨╡╨░╨╗╨╕╨╖╨╛╨▓╨░╨╜╨╛\n", cmd)
+	return exitStub
+}
+
+func usage(w io.Writer) {
+	fmt.Fprintln(w, "╨╕╤ü╨┐╨╛╨╗╤î╨╖╨╛╨▓╨░╨╜╨╕╨╡: parser-v2 <run|status|recompute|export> [╤ä╨╗╨░╨│╨╕]")
+	fmt.Fprintln(w, "╤ä╨╗╨░╨│╨╕: -config PATH -run N -rubric a,b -source yandex|2gis|both -max-pages N -min-reviews N")
+}
diff --git a/parser/v2/internal/cli/cli_test.go b/parser/v2/internal/cli/cli_test.go
new file mode 100644
index 0000000..098242d
--- /dev/null
+++ b/parser/v2/internal/cli/cli_test.go
@@ -0,0 +1,109 @@
+package cli
+
+import (
+	"bytes"
+	"strings"
+	"testing"
+)
+
+// runCLI ╨┐╤Ç╨╛╨│╨╛╨╜╤Å╨╡╤é run ╤ü ╨▒╤â╤ä╨╡╤Ç╨░╨╝╨╕ ΓÇö ╤é╨╡╤ü╤é╤ï ╨╜╨╡ ╨┐╨╕╤ê╤â╤é ╨▓ ╤Ç╨╡╨░╨╗╤î╨╜╤ï╨╡ stdout/stderr.
+func runCLI(args ...string) (code int, stdout, stderr string) {
+	var out, errb bytes.Buffer
+	code = run(args, &out, &errb)
+	return code, out.String(), errb.String()
+}
+
+func TestStubCommandsReturn3(t *testing.T) {
+	for _, cmd := range []string{"run", "status", "recompute", "export"} {
+		t.Run(cmd, func(t *testing.T) {
+			code, stdout, stderr := runCLI(cmd)
+			if code != 3 {
+				t.Fatalf("╨║╨╛╨┤ = %d, ╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î 3", code)
+			}
+			if stdout != "" {
+				t.Errorf("stdout ╨┤╨╛╨╗╨╢╨╡╨╜ ╨▒╤ï╤é╤î ╨┐╤â╤ü╤é, ╨┐╨╛╨╗╤â╤ç╨╡╨╜╨╛ %q", stdout)
+			}
+			if !strings.Contains(stderr, "╨ñ3+: ╨╜╨╡ ╤Ç╨╡╨░╨╗╨╕╨╖╨╛╨▓╨░╨╜╨╛") {
+				t.Errorf("╨▓ stderr ╨╜╨╡╤é ╨╖╨░╨│╨╗╤â╤ê╨║╨╕ ┬½╨ñ3+: ╨╜╨╡ ╤Ç╨╡╨░╨╗╨╕╨╖╨╛╨▓╨░╨╜╨╛┬╗, ╨┐╨╛╨╗╤â╤ç╨╡╨╜╨╛ %q", stderr)
+			}
+		})
+	}
+}
+
+func TestUnknownCommandReturns2(t *testing.T) {
+	code, stdout, stderr := runCLI("bogus")
+	if code != 2 {
+		t.Fatalf("╨║╨╛╨┤ = %d, ╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î 2", code)
+	}
+	if stdout != "" {
+		t.Errorf("stdout ╨┤╨╛╨╗╨╢╨╡╨╜ ╨▒╤ï╤é╤î ╨┐╤â╤ü╤é, ╨┐╨╛╨╗╤â╤ç╨╡╨╜╨╛ %q", stdout)
+	}
+	if !strings.Contains(stderr, "╨╕╤ü╨┐╨╛╨╗╤î╨╖╨╛╨▓╨░╨╜╨╕╨╡") {
+		t.Errorf("╨▓ stderr ╨╜╨╡╤é usage, ╨┐╨╛╨╗╤â╤ç╨╡╨╜╨╛ %q", stderr)
+	}
+}
+
+func TestNoArgsReturns2(t *testing.T) {
+	code, _, stderr := runCLI()
+	if code != 2 {
+		t.Fatalf("╨║╨╛╨┤ = %d, ╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î 2", code)
+	}
+	if !strings.Contains(stderr, "╨╕╤ü╨┐╨╛╨╗╤î╨╖╨╛╨▓╨░╨╜╨╕╨╡") {
+		t.Errorf("╨▓ stderr ╨╜╨╡╤é usage, ╨┐╨╛╨╗╤â╤ç╨╡╨╜╨╛ %q", stderr)
+	}
+}
+
+func TestFlagsParsed(t *testing.T) {
+	code, _, stderr := runCLI("run",
+		"-config", "x.yaml",
+		"-run", "5",
+		"-rubric", "╤ü╨░╨╜╤é╨╡╤à╨╜╨╕╨║╨░",
+		"-source", "2gis",
+		"-max-pages", "3",
+		"-min-reviews", "10",
+	)
+	if code != 3 {
+		t.Fatalf("╨║╨╛╨┤ = %d, ╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î 3; stderr: %q", code, stderr)
+	}
+	if strings.Contains(stderr, "flag provided but not defined") {
+		t.Errorf("╤ä╨╗╨░╨│ ╨╜╨╡ ╤Ç╨░╤ü╨┐╨╛╨╖╨╜╨░╨╜: %q", stderr)
+	}
+}
+
+func TestSourceValues(t *testing.T) {
+	for _, src := range []string{"yandex", "2gis", "both"} {
+		t.Run(src, func(t *testing.T) {
+			code, _, stderr := runCLI("status", "-source", src)
+			if code != 3 {
+				t.Fatalf("-source %s: ╨║╨╛╨┤ = %d, ╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î 3; stderr: %q", src, code, stderr)
+			}
+		})
+	}
+}
+
+func TestInvalidSourceReturns2(t *testing.T) {
+	code, _, stderr := runCLI("status", "-source", "google")
+	if code != 2 {
+		t.Fatalf("╨║╨╛╨┤ = %d, ╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î 2", code)
+	}
+	if !strings.Contains(stderr, "╨╜╨╡╨┤╨╛╨┐╤â╤ü╤é╨╕╨╝╤ï╨╣ -source") {
+		t.Errorf("╨╜╨╡╤é ╤ü╨╛╨╛╨▒╤ë╨╡╨╜╨╕╤Å ╨╛ ╨╜╨╡╨┤╨╛╨┐╤â╤ü╤é╨╕╨╝╨╛╨╝ ╨╕╤ü╤é╨╛╤ç╨╜╨╕╨║╨╡, ╨┐╨╛╨╗╤â╤ç╨╡╨╜╨╛ %q", stderr)
+	}
+}
+
+func TestUnknownFlagReturns2(t *testing.T) {
+	code, _, _ := runCLI("status", "-bogus")
+	if code != 2 {
+		t.Fatalf("╨║╨╛╨┤ = %d, ╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î 2", code)
+	}
+}
+
+// TestMainWiring ΓÇö ╨╕╤ü╤à╨╛╨┤╨╜╤ï╨╡ ╨║╨╡╨╣╤ü╤ï ╨╕╨╖ ╨▒╤Ç╨╕╤ä╨░: Main ╨╜╨╡ ╨┐╨░╨╜╨╕╨║╤â╨╡╤é ╨╕ ╨▓╨╛╨╖╨▓╤Ç╨░╤ë╨░╨╡╤é ╨║╨╛╨┤╤ï.
+func TestMainWiring(t *testing.T) {
+	if code := Main([]string{"status", "-config", "x.yaml"}); code != 3 {
+		t.Fatalf("Main(status): ╨║╨╛╨┤ = %d, ╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î 3", code)
+	}
+	if code := Main([]string{"bogus"}); code != 2 {
+		t.Fatalf("Main(bogus): ╨║╨╛╨┤ = %d, ╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î 2", code)
+	}
+}
diff --git a/parser/v2/main.go b/parser/v2/main.go
new file mode 100644
index 0000000..6e9e279
--- /dev/null
+++ b/parser/v2/main.go
@@ -0,0 +1,12 @@
+// parser-v2 ΓÇö ╨┐╨░╤Ç╤ü╨╡╤Ç ╨╗╨╕╨┤╨╛╨▓ v2 (╨║╨░╤Ç╨║╨░╤ü ╨ñ2).
+package main
+
+import (
+	"os"
+
+	"evanora/parser/v2/internal/cli"
+)
+
+func main() {
+	os.Exit(cli.Main(os.Args[1:]))
+}
