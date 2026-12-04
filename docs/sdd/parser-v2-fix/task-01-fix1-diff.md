## Commits
d0c1320 fix(v2): -rubric ΓÇö ╨┐╨╛╨▓╤é╨╛╤Ç╤Å╨╡╨╝╤ï╨╣ ╤ä╨╗╨░╨│ (╤Ç╨╡╨▓╤î╤Ä Task 1)

## Stat
 parser/v2/internal/cli/cli.go      | 42 +++++++++++++++++++++++++++-----------
 parser/v2/internal/cli/cli_test.go | 13 ++++++++++++
 2 files changed, 43 insertions(+), 12 deletions(-)

## Diff
diff --git a/parser/v2/internal/cli/cli.go b/parser/v2/internal/cli/cli.go
index 0378f48..b116018 100644
--- a/parser/v2/internal/cli/cli.go
+++ b/parser/v2/internal/cli/cli.go
@@ -2,74 +2,92 @@
 //
 // ╨ƒ╨╛╨║╨░ ╤ì╤é╨╛ ╨║╨░╤Ç╨║╨░╤ü: ╨║╨╛╨╝╨░╨╜╨┤╤ï ╤Ç╨░╨╖╨▒╨╕╤Ç╨░╤Ä╤é╤ü╤Å ╨╕ ╨▓╨░╨╗╨╕╨┤╨╕╤Ç╤â╤Ä╤é╤ü╤Å, ╨╜╨╛ ╨┐╨░╨╣╨┐╨╗╨░╨╣╨╜ ╨┐╨╛╤Å╨▓╨╕╤é╤ü╤Å
 // ╨▓ ╨ñ3+ ╨╕ ╨▓╨╡╤Ç╨╜╤æ╤é ╨║╨╛╨┤ 3 (┬½╨╜╨╡ ╤Ç╨╡╨░╨╗╨╕╨╖╨╛╨▓╨░╨╜╨╛┬╗).
 package cli
 
 import (
 	"flag"
 	"fmt"
 	"io"
 	"os"
+	"strings"
 )
 
 const (
 	exitUsage = 2 // ╨╛╤ê╨╕╨▒╨║╨░ ╨╕╤ü╨┐╨╛╨╗╤î╨╖╨╛╨▓╨░╨╜╨╕╤Å: ╨╜╨╡╨╕╨╖╨▓╨╡╤ü╤é╨╜╨░╤Å ╨║╨╛╨╝╨░╨╜╨┤╨░ ╨╕╨╗╨╕ ╤ä╨╗╨░╨│
 	exitStub  = 3 // ╨║╨╛╨╝╨░╨╜╨┤╨░ ╨╡╤ë╤æ ╨╜╨╡ ╤Ç╨╡╨░╨╗╨╕╨╖╨╛╨▓╨░╨╜╨░ (╨ñ3+)
 )
 
 // options ΓÇö ╤Ç╨░╨╖╨╛╨▒╤Ç╨░╨╜╨╜╤ï╨╡ ╤ä╨╗╨░╨│╨╕ ╨║╨╛╨╝╨░╨╜╨┤╨╜╨╛╨╣ ╤ü╤é╤Ç╨╛╨║╨╕.
 type options struct {
 	config     string
 	runID      int
-	rubric     string
+	rubric     stringList
 	source     string
 	maxPages   int
 	minReviews int
 }
 
+// stringList ΓÇö ╨┐╨╛╨▓╤é╨╛╤Ç╤Å╨╡╨╝╤ï╨╣ ╤ü╤é╤Ç╨╛╨║╨╛╨▓╤ï╨╣ ╤ä╨╗╨░╨│: ╨║╨░╨╢╨┤╨╛╨╡ ╨▓╤à╨╛╨╢╨┤╨╡╨╜╨╕╨╡ -rubric
+// ╨┤╨╛╨▒╨░╨▓╨╗╤Å╨╡╤é╤ü╤Å ╨▓ ╤ü╨┐╨╕╤ü╨╛╨║, ╨╖╨╜╨░╤ç╨╡╨╜╨╕╤Å ╨╜╨╡ ╨┐╨╡╤Ç╨╡╨╖╨░╨┐╨╕╤ü╤ï╨▓╨░╤Ä╤é ╨┤╤Ç╤â╨│ ╨┤╤Ç╤â╨│╨░.
+type stringList []string
+
+func (l *stringList) String() string { return strings.Join(*l, ",") }
+
+func (l *stringList) Set(v string) error {
+	*l = append(*l, v)
+	return nil
+}
+
 // Main ΓÇö ╤é╨╛╤ç╨║╨░ ╨▓╤à╨╛╨┤╨░ CLI; ╨▓╨╛╨╖╨▓╤Ç╨░╤ë╨░╨╡╤é ╨║╨╛╨┤ ╨▓╤ï╤à╨╛╨┤╨░ ╨┐╤Ç╨╛╤å╨╡╤ü╤ü╨░.
 func Main(args []string) int {
 	return run(args, os.Stdout, os.Stderr)
 }
 
 // run ΓÇö ╤é╨╡╤ü╤é╨╕╤Ç╤â╨╡╨╝╨░╤Å ╤ç╨░╤ü╤é╤î Main: ╨┐╨╛╤é╨╛╨║╨╕ ╨▓╤ï╨▓╨╛╨┤╨░ ╨┐╨╡╤Ç╨╡╨┤╨░╤Ä╤é╤ü╤Å ╤Å╨▓╨╜╨╛.
 func run(args []string, stdout, stderr io.Writer) int {
 	if len(args) == 0 {
 		usage(stderr)
 		return exitUsage
 	}
 	cmd := args[0]
 	switch cmd {
 	case "run", "status", "recompute", "export":
 	default:
 		fmt.Fprintf(stderr, "╨╜╨╡╨╕╨╖╨▓╨╡╤ü╤é╨╜╨░╤Å ╨║╨╛╨╝╨░╨╜╨┤╨░: %s\n", cmd)
 		usage(stderr)
 		return exitUsage
 	}
 
-	var opts options
-	fs := flag.NewFlagSet("parser-v2 "+cmd, flag.ContinueOnError)
-	fs.SetOutput(stderr)
-	fs.Usage = func() { usage(stderr) }
-	fs.StringVar(&opts.config, "config", "config.yaml", "╨┐╤â╤é╤î ╨║ config.yaml")
-	fs.IntVar(&opts.runID, "run", 0, "run_id (0 = ╨┐╨╛╤ü╨╗╨╡╨┤╨╜╨╕╨╣ ╨┐╤Ç╨╛╨│╨╛╨╜)")
-	fs.StringVar(&opts.rubric, "rubric", "", "╤Ç╤â╨▒╤Ç╨╕╨║╨╕ ╤ç╨╡╤Ç╨╡╨╖ ╨╖╨░╨┐╤Å╤é╤â╤Ä")
-	fs.StringVar(&opts.source, "source", "both", "╨╕╤ü╤é╨╛╤ç╨╜╨╕╨║: yandex|2gis|both")
-	fs.IntVar(&opts.maxPages, "max-pages", 0, "╨╝╨░╨║╤ü╨╕╨╝╤â╨╝ ╤ü╤é╤Ç╨░╨╜╨╕╤å ╨╜╨░ ╤Ç╤â╨▒╤Ç╨╕╨║╤â (0 = ╨╕╨╖ ╨║╨╛╨╜╤ä╨╕╨│╨░)")
-	fs.IntVar(&opts.minReviews, "min-reviews", 0, "╨╝╨╕╨╜╨╕╨╝╤â╨╝ ╨╛╤é╨╖╤ï╨▓╨╛╨▓ (0 = ╨╕╨╖ ╨║╨╛╨╜╤ä╨╕╨│╨░)")
+	fs, opts := newFlagSet(cmd, stderr)
 	if err := fs.Parse(args[1:]); err != nil {
 		return exitUsage
 	}
 	if opts.source != "yandex" && opts.source != "2gis" && opts.source != "both" {
 		fmt.Fprintf(stderr, "╨╜╨╡╨┤╨╛╨┐╤â╤ü╤é╨╕╨╝╤ï╨╣ -source: %s (╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î yandex|2gis|both)\n", opts.source)
 		usage(stderr)
 		return exitUsage
 	}
 
 	fmt.Fprintf(stderr, "%s: ╨ñ3+: ╨╜╨╡ ╤Ç╨╡╨░╨╗╨╕╨╖╨╛╨▓╨░╨╜╨╛\n", cmd)
 	return exitStub
 }
 
+// newFlagSet ╤ü╨╛╨▒╨╕╤Ç╨░╨╡╤é ╨╜╨░╨▒╨╛╤Ç ╤ä╨╗╨░╨│╨╛╨▓ ╨║╨╛╨╝╨░╨╜╨┤╤ï; run ╨╕ ╤é╨╡╤ü╤é╤ï ╨╕╤ü╨┐╨╛╨╗╤î╨╖╤â╤Ä╤é ╨╡╨│╨╛.
+func newFlagSet(cmd string, stderr io.Writer) (*flag.FlagSet, *options) {
+	opts := &options{}
+	fs := flag.NewFlagSet("parser-v2 "+cmd, flag.ContinueOnError)
+	fs.SetOutput(stderr)
+	fs.Usage = func() { usage(stderr) }
+	fs.StringVar(&opts.config, "config", "config.yaml", "╨┐╤â╤é╤î ╨║ config.yaml")
+	fs.IntVar(&opts.runID, "run", 0, "run_id (0 = ╨┐╨╛╤ü╨╗╨╡╨┤╨╜╨╕╨╣ ╨┐╤Ç╨╛╨│╨╛╨╜)")
+	fs.Var(&opts.rubric, "rubric", "╤Ç╤â╨▒╤Ç╨╕╨║╨╕ ╨┤╨╗╤Å ╨╛╨▒╤à╨╛╨┤╨░; ╤ä╨╗╨░╨│ ╨╝╨╛╨╢╨╜╨╛ ╨┐╨╛╨▓╤é╨╛╤Ç╤Å╤é╤î")
+	fs.StringVar(&opts.source, "source", "both", "╨╕╤ü╤é╨╛╤ç╨╜╨╕╨║: yandex|2gis|both")
+	fs.IntVar(&opts.maxPages, "max-pages", 0, "╨╝╨░╨║╤ü╨╕╨╝╤â╨╝ ╤ü╤é╤Ç╨░╨╜╨╕╤å ╨╜╨░ ╤Ç╤â╨▒╤Ç╨╕╨║╤â (0 = ╨╕╨╖ ╨║╨╛╨╜╤ä╨╕╨│╨░)")
+	fs.IntVar(&opts.minReviews, "min-reviews", 0, "╨╝╨╕╨╜╨╕╨╝╤â╨╝ ╨╛╤é╨╖╤ï╨▓╨╛╨▓ (0 = ╨╕╨╖ ╨║╨╛╨╜╤ä╨╕╨│╨░)")
+	return fs, opts
+}
+
 func usage(w io.Writer) {
 	fmt.Fprintln(w, "╨╕╤ü╨┐╨╛╨╗╤î╨╖╨╛╨▓╨░╨╜╨╕╨╡: parser-v2 <run|status|recompute|export> [╤ä╨╗╨░╨│╨╕]")
-	fmt.Fprintln(w, "╤ä╨╗╨░╨│╨╕: -config PATH -run N -rubric a,b -source yandex|2gis|both -max-pages N -min-reviews N")
+	fmt.Fprintln(w, "╤ä╨╗╨░╨│╨╕: -config PATH -run N -rubric R (╨╝╨╛╨╢╨╜╨╛ ╨┐╨╛╨▓╤é╨╛╤Ç╤Å╤é╤î) -source yandex|2gis|both -max-pages N -min-reviews N")
 }
diff --git a/parser/v2/internal/cli/cli_test.go b/parser/v2/internal/cli/cli_test.go
index 098242d..aec2ff0 100644
--- a/parser/v2/internal/cli/cli_test.go
+++ b/parser/v2/internal/cli/cli_test.go
@@ -1,14 +1,16 @@
 package cli
 
 import (
 	"bytes"
+	"io"
+	"slices"
 	"strings"
 	"testing"
 )
 
 // runCLI ╨┐╤Ç╨╛╨│╨╛╨╜╤Å╨╡╤é run ╤ü ╨▒╤â╤ä╨╡╤Ç╨░╨╝╨╕ ΓÇö ╤é╨╡╤ü╤é╤ï ╨╜╨╡ ╨┐╨╕╤ê╤â╤é ╨▓ ╤Ç╨╡╨░╨╗╤î╨╜╤ï╨╡ stdout/stderr.
 func runCLI(args ...string) (code int, stdout, stderr string) {
 	var out, errb bytes.Buffer
 	code = run(args, &out, &errb)
 	return code, out.String(), errb.String()
 }
@@ -91,19 +93,30 @@ func TestInvalidSourceReturns2(t *testing.T) {
 	}
 }
 
 func TestUnknownFlagReturns2(t *testing.T) {
 	code, _, _ := runCLI("status", "-bogus")
 	if code != 2 {
 		t.Fatalf("╨║╨╛╨┤ = %d, ╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î 2", code)
 	}
 }
 
+func TestRubricFlagRepeatable(t *testing.T) {
+	fs, opts := newFlagSet("run", io.Discard)
+	if err := fs.Parse([]string{"-rubric", "a", "-rubric", "b"}); err != nil {
+		t.Fatalf("╤Ç╨░╨╖╨▒╨╛╤Ç ╤ä╨╗╨░╨│╨╛╨▓: %v", err)
+	}
+	want := stringList{"a", "b"}
+	if !slices.Equal(opts.rubric, want) {
+		t.Fatalf("-rubric ╤ü╨╛╨▒╤Ç╨░╨╗ %q, ╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î %q", opts.rubric, want)
+	}
+}
+
 // TestMainWiring ΓÇö ╨╕╤ü╤à╨╛╨┤╨╜╤ï╨╡ ╨║╨╡╨╣╤ü╤ï ╨╕╨╖ ╨▒╤Ç╨╕╤ä╨░: Main ╨╜╨╡ ╨┐╨░╨╜╨╕╨║╤â╨╡╤é ╨╕ ╨▓╨╛╨╖╨▓╤Ç╨░╤ë╨░╨╡╤é ╨║╨╛╨┤╤ï.
 func TestMainWiring(t *testing.T) {
 	if code := Main([]string{"status", "-config", "x.yaml"}); code != 3 {
 		t.Fatalf("Main(status): ╨║╨╛╨┤ = %d, ╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î 3", code)
 	}
 	if code := Main([]string{"bogus"}); code != 2 {
 		t.Fatalf("Main(bogus): ╨║╨╛╨┤ = %d, ╨╛╨╢╨╕╨┤╨░╨╗╨╛╤ü╤î 2", code)
 	}
 }
