## Commits
574f842 feat(v2): export ΓÇö ╨║╨╛╨╜╤é╤Ç╨░╨║╤é 24 ╨║╨╛╨╗╨╛╨╜╨╛╨║ ╨╕ status-JSON (R8)
b0b340e feat(v2): verify ΓÇö query/key ╨┐╨╛ R1/┬º11a (╤ü╨╡╤é╤î ΓÇö ╨ñ4)
efc9b75 feat(v2): sources ΓÇö URL-╤ê╨░╨▒╨╗╨╛╨╜╤ï v1 ╨╕ ╤ä╨╛╤Ç╨╝╨░╤é╤ï ╨┤╨╢╨╛╨▒╨╛╨▓ R6
7fda902 fix(v2): match ΓÇö guard ╨┐╤â╤ü╤é╤ï╤à ╨╕╨╝╤æ╨╜ (╤Ç╨╡╨▓╤î╤Ä Task 8)
6013b16 feat(v2): match ΓÇö ╤é╨░╨▒╨╗╨╕╤å╨░ ╨╝╨╡╤é╨╛╨┤╨╛╨▓ v1 (RECON ┬º1/┬º6)
9d6b8ea test(v2): pin leads.solvency NOT NULL DEFAULT 0 (╤Ç╨╡╨▓╤î╤Ä Task 7)
9c0710e feat(v2): store ΓÇö ╤ü╤à╨╡╨╝╨░ ┬º8, UNIQUE-╨╕╨┤╨╡╨╝╨┐╨╛╤é╨╡╨╜╤é╨╜╨╛╤ü╤é╤î, ╨║╤ì╤ê╨╕ ╨┐╤Ç╨╛╨▓╨╡╤Ç╨╛╨║
2822e35 feat(v2): solvency ΓÇö ╤ä╨╛╤Ç╨╝╤â╨╗╨░ score.yaml, why, tier (R2/R9/R12/R13)
9f30035 fix(v2): score.Load ΓÇö fail-fast ╨▒╨╡╨╖ multiplier/scale (╤Ç╨╡╨▓╤î╤Ä ╨▒╨░╤é╤ç╨░)
4323b80 feat(v2): dedup ΓÇö fingerprint-╨║╨╗╤Ä╤ç ╤ü╤â╤ë╨╜╨╛╤ü╤é╨╕ (R4)
ec98184 feat(v2): score.Load ΓÇö ╨▓╨╡╤ü╨░ score.yaml ╨┐╨╛ ╨╕╨╝╨╡╨╜╨╕
ec531b3 feat(v2): threshold.Pass ΓÇö ╨╡╨┤╨╕╨╜╤ï╨╣ ╨┐╨╛╤Ç╨╛╨│ R5
6c66915 fix(v2): FingerprintV1 ╨▒╨╡╨╖ ╤ä╨╛╨╗╨▒╤ì╨║╨░ + R4-╤ü╨╡╨╝╨░╨╜╤é╨╕╨║╨░ (╤Ç╨╡╨▓╤î╤Ä Task 3)
5aac8a9 feat(v2): normalize ΓÇö ╤ä╨╛╤Ç╨╝╤â╨╗╤ï v1 + ╨║╨░╨╜╨╛╨╜╨╕╨╖╨░╤å╨╕╤Å R4
6b3c00b feat(v2): config + ╨║╨╛╨╜╤ä╨╕╨│ v2 ╤ü domains/robots (┬º9)
d0c1320 fix(v2): -rubric ΓÇö ╨┐╨╛╨▓╤é╨╛╤Ç╤Å╨╡╨╝╤ï╨╣ ╤ä╨╗╨░╨│ (╤Ç╨╡╨▓╤î╤Ä Task 1)
9ab34f2 feat(v2): ╨║╨░╤Ç╨║╨░╤ü ╨╝╨╛╨┤╤â╨╗╤Å ╨╕ CLI

## Stat
 parser/v2/config.yaml                            | 225 ++++++++++++
 parser/v2/go.mod                                 |  20 ++
 parser/v2/go.sum                                 |  24 ++
 parser/v2/internal/cli/cli.go                    |  93 +++++
 parser/v2/internal/cli/cli_test.go               | 122 +++++++
 parser/v2/internal/config/config.go              | 210 ++++++++++++
 parser/v2/internal/config/config_test.go         | 183 ++++++++++
 parser/v2/internal/dedup/dedup.go                |  13 +
 parser/v2/internal/dedup/dedup_test.go           |  35 ++
 parser/v2/internal/export/export.go              |  58 ++++
 parser/v2/internal/export/export_test.go         | 113 +++++++
 parser/v2/internal/match/match.go                | 195 +++++++++++
 parser/v2/internal/match/match_test.go           | 414 +++++++++++++++++++++++
 parser/v2/internal/normalize/normalize.go        | 330 ++++++++++++++++++
 parser/v2/internal/normalize/normalize_test.go   | 325 ++++++++++++++++++
 parser/v2/internal/score/score.go                | 115 +++++++
 parser/v2/internal/score/score_test.go           | 180 ++++++++++
 parser/v2/internal/solvency/solvency.go          | 210 ++++++++++++
 parser/v2/internal/solvency/solvency_test.go     | 378 +++++++++++++++++++++
 parser/v2/internal/sources/twogis/twogis.go      |  33 ++
 parser/v2/internal/sources/twogis/twogis_test.go |  43 +++
 parser/v2/internal/sources/yandex/yandex.go      |  42 +++
 parser/v2/internal/sources/yandex/yandex_test.go |  71 ++++
 parser/v2/internal/store/schema.go               | 187 ++++++++++
 parser/v2/internal/store/store.go                | 390 +++++++++++++++++++++
 parser/v2/internal/store/store_test.go           | 407 ++++++++++++++++++++++
 parser/v2/internal/threshold/threshold.go        |  28 ++
 parser/v2/internal/threshold/threshold_test.go   |  64 ++++
 parser/v2/internal/verify/verify.go              |  57 ++++
 parser/v2/internal/verify/verify_test.go         | 103 ++++++
 parser/v2/main.go                                |  12 +
 31 files changed, 4680 insertions(+)

## Diff
diff --git a/parser/v2/config.yaml b/parser/v2/config.yaml
new file mode 100644
index 0000000..c0adcff
--- /dev/null
+++ b/parser/v2/config.yaml
@@ -0,0 +1,225 @@
+# Конфиг парсера v2.
+#
+# Значения секций city/districts/niches/sources/filters/verify/rate/matching/
+# user_agent взяты из parser/config.yaml (живой конфиг v1-бинарника).
+# Добавления v2 (V2-SPEC §9): rate.robots, domains, storage v2, score_path.
+# Секции browser/telegram/quality/storage.raw_jsonl в v2 не используются —
+# при загрузке Load предупреждает о них (V2-SPEC §2).
+
+city: Казань
+city_slug: kazan
+yandex_region: "43"
+
+# Яндекс отдаёт максимум ~75 организаций на один поисковый запрос.
+# Районные варианты умножают покрытие, 2ГИС остаётся без изменений.
+districts:
+  - Вахитовский
+  - Приволжский
+  - Советский
+  - Ново-Савиновский
+  - Авиастроительный
+  - Кировский
+  - Московский
+
+niches:
+  - name: Красота и уход
+    rubrics:
+      - барбершоп
+      - салон красоты
+      - ногтевая студия
+      - массаж
+      - косметология
+      - брови и ресницы
+      - тату салон
+      - эпиляция
+      - парикмахерская
+      - шугаринг
+      - лазерная эпиляция
+      - спа
+  - name: Медицина
+    rubrics:
+      - стоматология
+      - медицинский центр
+      - клиника
+      - лаборатория
+      - узи
+      - офтальмология
+      - имплантация зубов
+      - ортодонтия
+      - пластическая хирургия
+      - дерматология
+  - name: Ремонт и стройка
+    rubrics:
+      - ремонт квартир
+      - натяжные потолки
+      - окна
+      - кухни на заказ
+      - шкафы-купе
+      - электрик
+      - сантехника
+      - дизайн интерьера
+      - ремонт под ключ
+      - клининг
+      - заборы
+      - кондиционеры
+
+sources:
+  yandex: true
+  2gis: true
+
+# Путь к score.yaml (веса solvency) — относительно каталога этого конфига.
+score_path: ../../score.yaml
+
+filters:
+  min_reviews: 50
+  min_rating: 4.0
+  max_pages: 80
+  ignore_booking_sites: true
+
+# Секция v1: в v2 tier считается по score.yaml.thresholds (R2), поля
+# игнорируются с предупреждением при загрузке.
+quality:
+  tier_a_score: 70
+  tier_b_score: 45
+  telegram_limit: 30
+  max_shared_phone: 3
+  niche_value:
+    Красота и уход: 1.0
+    Медицина: 1.25
+    Ремонт и стройка: 1.35
+    Прочее: 0.7
+
+verify:
+  enabled: true
+  delay_ms: 2000
+  timeout_ms: 12000
+  max_per_run: 100
+  cache_days: 30
+
+rate:
+  delay_ms: 1100
+  jitter_ms: 400
+  timeout_ms: 30000
+  retries: 3
+  robots: true # NEW (R3): уважать robots.txt
+
+# NEW (LinkKind/has_site): классификация хостов. Совпадение — точное имя хоста
+# или суффикс-домен (*.{домен}). Списки перенесены из бинарника v1 (RECON §5),
+# изменение списка — правкой конфига, без кода.
+domains:
+  booking: # онлайн-запись (filters.ignore_booking_sites)
+    - yclients.com
+    - yclients.ru
+    - dikidi.ru
+    - dikidi.net
+    - navse360.ru
+    - beautypro.ru
+    - sberhealth.ru
+  socials: # соцсети/мессенджеры → orgs.socials
+    - vk.com
+    - vk.ru
+    - t.me
+    - telegram.me
+    - wa.me
+    - whatsapp.com
+    - max.ru
+    - instagram.com
+    - facebook.com
+    - ok.ru
+    - youtube.com
+    - youtu.be
+    - tiktok.com
+    - taplink.cc
+    - linktr.ee
+  ignore_site: # не «свой сайт» (агрегаторы, справочники, СМИ) — 66 доменов
+    - yclients.com
+    - yclients.ru
+    - navse360.ru
+    - dikidi.ru
+    - dikidi.net
+    - beautypro.ru
+    - vk.com
+    - vk.ru
+    - t.me
+    - telegram.me
+    - wa.me
+    - whatsapp.com
+    - max.ru
+    - instagram.com
+    - facebook.com
+    - ok.ru
+    - youtube.com
+    - youtu.be
+    - tiktok.com
+    - 2gis.ru
+    - flamp.ru
+    - yandex.ru
+    - ya.ru
+    - google.com
+    - goo.gl
+    - zoon.ru
+    - prodoctorov.ru
+    - napopravku.ru
+    - docdoc.ru
+    - sberhealth.ru
+    - yell.ru
+    - otzovik.com
+    - avito.ru
+    - youla.ru
+    - taplink.cc
+    - linktr.ee
+    - link.2gis.ru
+    - rubri.co
+    - mydash.ru
+    - spr.ru
+    - orgpage.ru
+    - orgportal.ru
+    - wikimapia.org
+    - wikipedia.org
+    - tripadvisor.ru
+    - tripadvisor.com
+    - hh.ru
+    - rabota.ru
+    - dzen.ru
+    - mail.ru
+    - livejournal.com
+    - pinterest.com
+    - tumblr.com
+    - viber.com
+    - telegram.org
+    - medportal.ru
+    - kp.ru
+    - ria.ru
+    - rbc.ru
+    - whocalls.me
+    - spravportal.ru
+    - zvonili.com
+    - kto-zvonil.com
+    - phonebook.ru
+    - telpoisk.ru
+    - nums.ru
+
+# storage v2 до приёмки: своя БД и свой каталог экспорта (эталонные
+# parser/data/scraper.db и parser/data/export не трогаются).
+storage:
+  db: ../data/v2.db
+  export_dir: ../data/export-v2
+  raw_jsonl: true # v1-поле, в v2 игнорируется с предупреждением
+
+# Секция v1: в v2 браузера нет, игнорируется с предупреждением.
+browser:
+  fallback: true
+  headless: true
+  profile_dir: data/browser
+  binary: ""
+  timeout_ms: 45000
+
+matching:
+  coord_meters: 40
+  name_threshold: 0.8
+
+# Секция v1: Telegram в v2 отсутствует, игнорируется с предупреждением.
+telegram:
+  delay_ms: 1200
+
+user_agent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36"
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
index 0000000..b116018
--- /dev/null
+++ b/parser/v2/internal/cli/cli.go
@@ -0,0 +1,93 @@
+// Package cli — командная строка парсера v2.
+//
+// Пока это каркас: команды разбираются и валидируются, но пайплайн появится
+// в Ф3+ и вернёт код 3 («не реализовано»).
+package cli
+
+import (
+	"flag"
+	"fmt"
+	"io"
+	"os"
+	"strings"
+)
+
+const (
+	exitUsage = 2 // ошибка использования: неизвестная команда или флаг
+	exitStub  = 3 // команда ещё не реализована (Ф3+)
+)
+
+// options — разобранные флаги командной строки.
+type options struct {
+	config     string
+	runID      int
+	rubric     stringList
+	source     string
+	maxPages   int
+	minReviews int
+}
+
+// stringList — повторяемый строковый флаг: каждое вхождение -rubric
+// добавляется в список, значения не перезаписывают друг друга.
+type stringList []string
+
+func (l *stringList) String() string { return strings.Join(*l, ",") }
+
+func (l *stringList) Set(v string) error {
+	*l = append(*l, v)
+	return nil
+}
+
+// Main — точка входа CLI; возвращает код выхода процесса.
+func Main(args []string) int {
+	return run(args, os.Stdout, os.Stderr)
+}
+
+// run — тестируемая часть Main: потоки вывода передаются явно.
+func run(args []string, stdout, stderr io.Writer) int {
+	if len(args) == 0 {
+		usage(stderr)
+		return exitUsage
+	}
+	cmd := args[0]
+	switch cmd {
+	case "run", "status", "recompute", "export":
+	default:
+		fmt.Fprintf(stderr, "неизвестная команда: %s\n", cmd)
+		usage(stderr)
+		return exitUsage
+	}
+
+	fs, opts := newFlagSet(cmd, stderr)
+	if err := fs.Parse(args[1:]); err != nil {
+		return exitUsage
+	}
+	if opts.source != "yandex" && opts.source != "2gis" && opts.source != "both" {
+		fmt.Fprintf(stderr, "недопустимый -source: %s (ожидалось yandex|2gis|both)\n", opts.source)
+		usage(stderr)
+		return exitUsage
+	}
+
+	fmt.Fprintf(stderr, "%s: Ф3+: не реализовано\n", cmd)
+	return exitStub
+}
+
+// newFlagSet собирает набор флагов команды; run и тесты используют его.
+func newFlagSet(cmd string, stderr io.Writer) (*flag.FlagSet, *options) {
+	opts := &options{}
+	fs := flag.NewFlagSet("parser-v2 "+cmd, flag.ContinueOnError)
+	fs.SetOutput(stderr)
+	fs.Usage = func() { usage(stderr) }
+	fs.StringVar(&opts.config, "config", "config.yaml", "путь к config.yaml")
+	fs.IntVar(&opts.runID, "run", 0, "run_id (0 = последний прогон)")
+	fs.Var(&opts.rubric, "rubric", "рубрики для обхода; флаг можно повторять")
+	fs.StringVar(&opts.source, "source", "both", "источник: yandex|2gis|both")
+	fs.IntVar(&opts.maxPages, "max-pages", 0, "максимум страниц на рубрику (0 = из конфига)")
+	fs.IntVar(&opts.minReviews, "min-reviews", 0, "минимум отзывов (0 = из конфига)")
+	return fs, opts
+}
+
+func usage(w io.Writer) {
+	fmt.Fprintln(w, "использование: parser-v2 <run|status|recompute|export> [флаги]")
+	fmt.Fprintln(w, "флаги: -config PATH -run N -rubric R (можно повторять) -source yandex|2gis|both -max-pages N -min-reviews N")
+}
diff --git a/parser/v2/internal/cli/cli_test.go b/parser/v2/internal/cli/cli_test.go
new file mode 100644
index 0000000..aec2ff0
--- /dev/null
+++ b/parser/v2/internal/cli/cli_test.go
@@ -0,0 +1,122 @@
+package cli
+
+import (
+	"bytes"
+	"io"
+	"slices"
+	"strings"
+	"testing"
+)
+
+// runCLI прогоняет run с буферами — тесты не пишут в реальные stdout/stderr.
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
+				t.Fatalf("код = %d, ожидалось 3", code)
+			}
+			if stdout != "" {
+				t.Errorf("stdout должен быть пуст, получено %q", stdout)
+			}
+			if !strings.Contains(stderr, "Ф3+: не реализовано") {
+				t.Errorf("в stderr нет заглушки «Ф3+: не реализовано», получено %q", stderr)
+			}
+		})
+	}
+}
+
+func TestUnknownCommandReturns2(t *testing.T) {
+	code, stdout, stderr := runCLI("bogus")
+	if code != 2 {
+		t.Fatalf("код = %d, ожидалось 2", code)
+	}
+	if stdout != "" {
+		t.Errorf("stdout должен быть пуст, получено %q", stdout)
+	}
+	if !strings.Contains(stderr, "использование") {
+		t.Errorf("в stderr нет usage, получено %q", stderr)
+	}
+}
+
+func TestNoArgsReturns2(t *testing.T) {
+	code, _, stderr := runCLI()
+	if code != 2 {
+		t.Fatalf("код = %d, ожидалось 2", code)
+	}
+	if !strings.Contains(stderr, "использование") {
+		t.Errorf("в stderr нет usage, получено %q", stderr)
+	}
+}
+
+func TestFlagsParsed(t *testing.T) {
+	code, _, stderr := runCLI("run",
+		"-config", "x.yaml",
+		"-run", "5",
+		"-rubric", "сантехника",
+		"-source", "2gis",
+		"-max-pages", "3",
+		"-min-reviews", "10",
+	)
+	if code != 3 {
+		t.Fatalf("код = %d, ожидалось 3; stderr: %q", code, stderr)
+	}
+	if strings.Contains(stderr, "flag provided but not defined") {
+		t.Errorf("флаг не распознан: %q", stderr)
+	}
+}
+
+func TestSourceValues(t *testing.T) {
+	for _, src := range []string{"yandex", "2gis", "both"} {
+		t.Run(src, func(t *testing.T) {
+			code, _, stderr := runCLI("status", "-source", src)
+			if code != 3 {
+				t.Fatalf("-source %s: код = %d, ожидалось 3; stderr: %q", src, code, stderr)
+			}
+		})
+	}
+}
+
+func TestInvalidSourceReturns2(t *testing.T) {
+	code, _, stderr := runCLI("status", "-source", "google")
+	if code != 2 {
+		t.Fatalf("код = %d, ожидалось 2", code)
+	}
+	if !strings.Contains(stderr, "недопустимый -source") {
+		t.Errorf("нет сообщения о недопустимом источнике, получено %q", stderr)
+	}
+}
+
+func TestUnknownFlagReturns2(t *testing.T) {
+	code, _, _ := runCLI("status", "-bogus")
+	if code != 2 {
+		t.Fatalf("код = %d, ожидалось 2", code)
+	}
+}
+
+func TestRubricFlagRepeatable(t *testing.T) {
+	fs, opts := newFlagSet("run", io.Discard)
+	if err := fs.Parse([]string{"-rubric", "a", "-rubric", "b"}); err != nil {
+		t.Fatalf("разбор флагов: %v", err)
+	}
+	want := stringList{"a", "b"}
+	if !slices.Equal(opts.rubric, want) {
+		t.Fatalf("-rubric собрал %q, ожидалось %q", opts.rubric, want)
+	}
+}
+
+// TestMainWiring — исходные кейсы из брифа: Main не паникует и возвращает коды.
+func TestMainWiring(t *testing.T) {
+	if code := Main([]string{"status", "-config", "x.yaml"}); code != 3 {
+		t.Fatalf("Main(status): код = %d, ожидалось 3", code)
+	}
+	if code := Main([]string{"bogus"}); code != 2 {
+		t.Fatalf("Main(bogus): код = %d, ожидалось 2", code)
+	}
+}
diff --git a/parser/v2/internal/config/config.go b/parser/v2/internal/config/config.go
new file mode 100644
index 0000000..7922904
--- /dev/null
+++ b/parser/v2/internal/config/config.go
@@ -0,0 +1,210 @@
+// Package config — чтение config.yaml парсера v2.
+//
+// Конфиг v2 — это конфиг v1 плюс добавления V2-SPEC §9 (domains, rate.robots,
+// storage v2, score_path). Секции v1, которых в v2 нет (browser, telegram,
+// quality, storage.raw_jsonl), загрузку не прерывают: они пропускаются, а Load
+// возвращает список предупреждений о них (§2 спеки).
+package config
+
+import (
+	"fmt"
+	"os"
+	"path/filepath"
+
+	"gopkg.in/yaml.v3"
+)
+
+// Config — настройки парсера v2. Storage.DB, Storage.ExportDir и ScorePath
+// уже разрешены относительно каталога конфига.
+type Config struct {
+	City         string
+	CitySlug     string
+	YandexRegion string
+	UserAgent    string
+	ScorePath    string
+	Districts    []string
+	Niches       map[string][]string // ниша → рубрики
+	Sources      struct {
+		Yandex bool
+		Twogis bool
+	}
+	Filters struct {
+		MinReviews         int
+		MinRating          float64
+		MaxPages           int
+		IgnoreBookingSites bool
+	}
+	Domains struct {
+		Booking    []string
+		Socials    []string
+		IgnoreSite []string
+	}
+	Rate struct {
+		DelayMS   int
+		JitterMS  int
+		TimeoutMS int
+		Retries   int
+		Robots    bool
+	}
+	Verify struct {
+		Enabled   bool
+		DelayMS   int
+		TimeoutMS int
+		MaxPerRun int
+		CacheDays int
+	}
+	Matching struct {
+		CoordMeters   int
+		NameThreshold float64
+	}
+	Storage struct {
+		DB        string
+		ExportDir string
+	}
+}
+
+// rawConfig — YAML-схема конфига, включая секции v1, которые v2 игнорирует.
+// Указатели нужны, чтобы отличить отсутствующий ключ от нулевого значения.
+type rawConfig struct {
+	City         string   `yaml:"city"`
+	CitySlug     string   `yaml:"city_slug"`
+	YandexRegion string   `yaml:"yandex_region"`
+	UserAgent    string   `yaml:"user_agent"`
+	ScorePath    string   `yaml:"score_path"`
+	Districts    []string `yaml:"districts"`
+	Niches       []struct {
+		Name    string   `yaml:"name"`
+		Rubrics []string `yaml:"rubrics"`
+	} `yaml:"niches"`
+	Sources struct {
+		Yandex bool `yaml:"yandex"`
+		Twogis bool `yaml:"2gis"`
+	} `yaml:"sources"`
+	Filters struct {
+		MinReviews         int     `yaml:"min_reviews"`
+		MinRating          float64 `yaml:"min_rating"`
+		MaxPages           int     `yaml:"max_pages"`
+		IgnoreBookingSites bool    `yaml:"ignore_booking_sites"`
+	} `yaml:"filters"`
+	Domains struct {
+		Booking    []string `yaml:"booking"`
+		Socials    []string `yaml:"socials"`
+		IgnoreSite []string `yaml:"ignore_site"`
+	} `yaml:"domains"`
+	Rate struct {
+		DelayMS   int  `yaml:"delay_ms"`
+		JitterMS  int  `yaml:"jitter_ms"`
+		TimeoutMS int  `yaml:"timeout_ms"`
+		Retries   int  `yaml:"retries"`
+		Robots    bool `yaml:"robots"`
+	} `yaml:"rate"`
+	Verify struct {
+		Enabled   bool `yaml:"enabled"`
+		DelayMS   int  `yaml:"delay_ms"`
+		TimeoutMS int  `yaml:"timeout_ms"`
+		MaxPerRun int  `yaml:"max_per_run"`
+		CacheDays int  `yaml:"cache_days"`
+	} `yaml:"verify"`
+	Matching struct {
+		CoordMeters   int     `yaml:"coord_meters"`
+		NameThreshold float64 `yaml:"name_threshold"`
+	} `yaml:"matching"`
+	Storage struct {
+		DB        string `yaml:"db"`
+		ExportDir string `yaml:"export_dir"`
+		RawJSONL  *bool  `yaml:"raw_jsonl"`
+	} `yaml:"storage"`
+
+	// Игнорируемые секции v1 — нужны только для предупреждений.
+	Quality struct {
+		TierAScore     *float64           `yaml:"tier_a_score"`
+		TierBScore     *float64           `yaml:"tier_b_score"`
+		TelegramLimit  *int               `yaml:"telegram_limit"`
+		MaxSharedPhone *int               `yaml:"max_shared_phone"`
+		NicheValue     map[string]float64 `yaml:"niche_value"`
+	} `yaml:"quality"`
+	Browser  *yaml.Node `yaml:"browser"`
+	Telegram *yaml.Node `yaml:"telegram"`
+}
+
+// Load читает config.yaml по пути path и возвращает настройки и предупреждения
+// о секциях, которые v2 игнорирует. Пути storage и score_path разрешаются
+// относительно каталога конфига.
+func Load(path string) (*Config, []string, error) {
+	data, err := os.ReadFile(path)
+	if err != nil {
+		return nil, nil, fmt.Errorf("config: чтение %s: %w", path, err)
+	}
+	raw := rawConfig{}
+	raw.Rate.Robots = true // R3: robots.txt уважается по умолчанию
+	if err := yaml.Unmarshal(data, &raw); err != nil {
+		return nil, nil, fmt.Errorf("config: разбор %s: %w", path, err)
+	}
+
+	base := filepath.Dir(path)
+	cfg := &Config{
+		City:         raw.City,
+		CitySlug:     raw.CitySlug,
+		YandexRegion: raw.YandexRegion,
+		UserAgent:    raw.UserAgent,
+		ScorePath:    resolvePath(base, raw.ScorePath),
+		Districts:    raw.Districts,
+		Niches:       make(map[string][]string, len(raw.Niches)),
+	}
+	for _, n := range raw.Niches {
+		cfg.Niches[n.Name] = n.Rubrics
+	}
+	cfg.Sources.Yandex = raw.Sources.Yandex
+	cfg.Sources.Twogis = raw.Sources.Twogis
+	cfg.Filters.MinReviews = raw.Filters.MinReviews
+	cfg.Filters.MinRating = raw.Filters.MinRating
+	cfg.Filters.MaxPages = raw.Filters.MaxPages
+	cfg.Filters.IgnoreBookingSites = raw.Filters.IgnoreBookingSites
+	cfg.Domains.Booking = raw.Domains.Booking
+	cfg.Domains.Socials = raw.Domains.Socials
+	cfg.Domains.IgnoreSite = raw.Domains.IgnoreSite
+	cfg.Rate.DelayMS = raw.Rate.DelayMS
+	cfg.Rate.JitterMS = raw.Rate.JitterMS
+	cfg.Rate.TimeoutMS = raw.Rate.TimeoutMS
+	cfg.Rate.Retries = raw.Rate.Retries
+	cfg.Rate.Robots = raw.Rate.Robots
+	cfg.Verify.Enabled = raw.Verify.Enabled
+	cfg.Verify.DelayMS = raw.Verify.DelayMS
+	cfg.Verify.TimeoutMS = raw.Verify.TimeoutMS
+	cfg.Verify.MaxPerRun = raw.Verify.MaxPerRun
+	cfg.Verify.CacheDays = raw.Verify.CacheDays
+	cfg.Matching.CoordMeters = raw.Matching.CoordMeters
+	cfg.Matching.NameThreshold = raw.Matching.NameThreshold
+	cfg.Storage.DB = resolvePath(base, raw.Storage.DB)
+	cfg.Storage.ExportDir = resolvePath(base, raw.Storage.ExportDir)
+
+	return cfg, raw.warnings(), nil
+}
+
+// warnings перечисляет секции v1, которые v2 не использует (§2 спеки).
+func (r *rawConfig) warnings() []string {
+	var w []string
+	add := func(condition bool, msg string) {
+		if condition {
+			w = append(w, msg)
+		}
+	}
+	add(r.Browser != nil, "browser: секция игнорируется в v2 (браузер не используется)")
+	add(r.Telegram != nil, "telegram: секция игнорируется в v2 (Telegram отсутствует)")
+	add(r.Storage.RawJSONL != nil, "storage.raw_jsonl: игнорируется в v2")
+	add(r.Quality.TierAScore != nil, "quality.tier_a_score: игнорируется в v2, tier считается по score.yaml.thresholds")
+	add(r.Quality.TierBScore != nil, "quality.tier_b_score: игнорируется в v2, tier считается по score.yaml.thresholds")
+	add(len(r.Quality.NicheValue) > 0, "quality.niche_value: игнорируется в v2, solvency считается строго по score.yaml")
+	add(r.Quality.TelegramLimit != nil, "quality.telegram_limit: не переносится в v2 (Telegram отсутствует)")
+	add(r.Quality.MaxSharedPhone != nil, "quality.max_shared_phone: не переносится в v2 (Telegram отсутствует)")
+	return w
+}
+
+// resolvePath разрешает путь p относительно каталога конфига base.
+// Пустое значение и абсолютный путь возвращаются как есть.
+func resolvePath(base, p string) string {
+	if p == "" || filepath.IsAbs(p) {
+		return p
+	}
+	return filepath.Join(base, p)
+}
diff --git a/parser/v2/internal/config/config_test.go b/parser/v2/internal/config/config_test.go
new file mode 100644
index 0000000..bac165d
--- /dev/null
+++ b/parser/v2/internal/config/config_test.go
@@ -0,0 +1,183 @@
+package config
+
+import (
+	"os"
+	"path/filepath"
+	"strings"
+	"testing"
+)
+
+// TestLoadV2Config проверяет реальный конфиг модуля: значения из v1-конфига,
+// добавления §9 спеки (domains/robots/storage/score_path) и предупреждения
+// об игнорируемых секциях.
+func TestLoadV2Config(t *testing.T) {
+	path := filepath.Join("..", "..", "config.yaml")
+	cfg, warnings, err := Load(path)
+	if err != nil {
+		t.Fatalf("Load(%q): %v", path, err)
+	}
+
+	// Город и общие скаляры — значения parser/config.yaml (v1).
+	if cfg.City != "Казань" {
+		t.Errorf("City = %q, ожидалось %q", cfg.City, "Казань")
+	}
+	if cfg.CitySlug != "kazan" {
+		t.Errorf("CitySlug = %q, ожидалось %q", cfg.CitySlug, "kazan")
+	}
+	if cfg.YandexRegion != "43" {
+		t.Errorf("YandexRegion = %q, ожидалось %q", cfg.YandexRegion, "43")
+	}
+	if !strings.Contains(cfg.UserAgent, "Mozilla/5.0") {
+		t.Errorf("UserAgent = %q, ожидалась строка Mozilla/5.0", cfg.UserAgent)
+	}
+
+	wantDistricts := []string{
+		"Вахитовский", "Приволжский", "Советский", "Ново-Савиновский",
+		"Авиастроительный", "Кировский", "Московский",
+	}
+	if len(cfg.Districts) != len(wantDistricts) {
+		t.Fatalf("Districts = %v, ожидалось %v", cfg.Districts, wantDistricts)
+	}
+	for i, d := range wantDistricts {
+		if cfg.Districts[i] != d {
+			t.Errorf("Districts[%d] = %q, ожидалось %q", i, cfg.Districts[i], d)
+		}
+	}
+
+	// niches: name → rubrics (§2).
+	if len(cfg.Niches) != 3 {
+		t.Fatalf("len(Niches) = %d, ожидалось 3", len(cfg.Niches))
+	}
+	if got := cfg.Niches["Красота и уход"]; len(got) != 12 || got[0] != "барбершоп" {
+		t.Errorf("Niches[Красота и уход] = %v, ожидалось 12 рубрик начиная с барбершоп", got)
+	}
+	if got := cfg.Niches["Медицина"]; len(got) != 10 || got[0] != "стоматология" {
+		t.Errorf("Niches[Медицина] = %v, ожидалось 10 рубрик начиная со стоматологии", got)
+	}
+	if got := cfg.Niches["Ремонт и стройка"]; len(got) != 12 || got[0] != "ремонт квартир" {
+		t.Errorf("Niches[Ремонт и стройка] = %v, ожидалось 12 рубрик начиная с ремонта квартир", got)
+	}
+
+	// Источники, фильтры, matching — значения v1.
+	if !cfg.Sources.Yandex || !cfg.Sources.Twogis {
+		t.Errorf("Sources = %+v, ожидались оба источника включёнными", cfg.Sources)
+	}
+	if cfg.Filters.MinReviews != 50 || cfg.Filters.MinRating != 4.0 ||
+		cfg.Filters.MaxPages != 80 || !cfg.Filters.IgnoreBookingSites {
+		t.Errorf("Filters = %+v, ожидалось {50 4 80 true}", cfg.Filters)
+	}
+	if cfg.Matching.CoordMeters != 40 || cfg.Matching.NameThreshold != 0.8 {
+		t.Errorf("Matching = %+v, ожидалось {40 0.8}", cfg.Matching)
+	}
+
+	// rate: значения v1 + robots: true (§9, R3).
+	if cfg.Rate.DelayMS != 1100 || cfg.Rate.JitterMS != 400 ||
+		cfg.Rate.TimeoutMS != 30000 || cfg.Rate.Retries != 3 {
+		t.Errorf("Rate = %+v, ожидалось {1100 400 30000 3}", cfg.Rate)
+	}
+	if !cfg.Rate.Robots {
+		t.Error("Rate.Robots = false, ожидалось true (§9)")
+	}
+
+	// verify — значения v1.
+	if !cfg.Verify.Enabled || cfg.Verify.DelayMS != 2000 || cfg.Verify.TimeoutMS != 12000 ||
+		cfg.Verify.MaxPerRun != 100 || cfg.Verify.CacheDays != 30 {
+		t.Errorf("Verify = %+v, ожидалось {true 2000 12000 100 30}", cfg.Verify)
+	}
+
+	// domains — дословные списки V2-SPEC §9.
+	if len(cfg.Domains.Booking) != 7 {
+		t.Errorf("len(Domains.Booking) = %d, ожидалось 7", len(cfg.Domains.Booking))
+	}
+	if len(cfg.Domains.Socials) != 15 {
+		t.Errorf("len(Domains.Socials) = %d, ожидалось 15", len(cfg.Domains.Socials))
+	}
+	if len(cfg.Domains.IgnoreSite) != 66 {
+		t.Errorf("len(Domains.IgnoreSite) = %d, ожидалось 66", len(cfg.Domains.IgnoreSite))
+	}
+	for _, c := range []struct {
+		list []string
+		want string
+	}{
+		{cfg.Domains.Booking, "yclients.com"},
+		{cfg.Domains.Socials, "t.me"},
+		{cfg.Domains.IgnoreSite, "2gis.ru"},
+		{cfg.Domains.IgnoreSite, "nums.ru"},
+	} {
+		if !contains(c.list, c.want) {
+			t.Errorf("в списке доменов нет %q: %v", c.want, c.list)
+		}
+	}
+
+	// storage и score_path разрешены относительно каталога конфига.
+	base := filepath.Dir(path)
+	if want := filepath.Join(base, "../data/v2.db"); cfg.Storage.DB != want {
+		t.Errorf("Storage.DB = %q, ожидалось %q", cfg.Storage.DB, want)
+	}
+	if want := filepath.Join(base, "../data/export-v2"); cfg.Storage.ExportDir != want {
+		t.Errorf("Storage.ExportDir = %q, ожидалось %q", cfg.Storage.ExportDir, want)
+	}
+	if want := filepath.Join(base, "../../score.yaml"); cfg.ScorePath != want {
+		t.Errorf("ScorePath = %q, ожидалось %q", cfg.ScorePath, want)
+	}
+	if _, err := os.Stat(cfg.ScorePath); err != nil {
+		t.Errorf("ScorePath %q недоступен: %v", cfg.ScorePath, err)
+	}
+
+	// Игнорируемые секции v1 должны попасть в предупреждения (§2).
+	joined := strings.Join(warnings, "\n")
+	for _, name := range []string{"browser", "telegram", "raw_jsonl", "tier_a_score", "niche_value"} {
+		if !strings.Contains(joined, name) {
+			t.Errorf("в warnings нет %q: %q", name, joined)
+		}
+	}
+}
+
+// TestLoadDefaultsAndErrors проверяет поведение на минимальном конфиге и ошибки
+// чтения/разбора: rate.robots по умолчанию true, лишних предупреждений нет.
+func TestLoadDefaultsAndErrors(t *testing.T) {
+	dir := t.TempDir()
+	path := filepath.Join(dir, "config.yaml")
+	body := "city: Тест\nrate:\n  delay_ms: 100\nstorage:\n  db: data/test.db\n"
+	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
+		t.Fatal(err)
+	}
+
+	cfg, warnings, err := Load(path)
+	if err != nil {
+		t.Fatalf("Load: %v", err)
+	}
+	if !cfg.Rate.Robots {
+		t.Error("Rate.Robots = false при отсутствии ключа, ожидалось true (default R3)")
+	}
+	if cfg.Rate.DelayMS != 100 {
+		t.Errorf("Rate.DelayMS = %d, ожидалось 100", cfg.Rate.DelayMS)
+	}
+	if len(warnings) != 0 {
+		t.Errorf("warnings = %v, ожидалось пусто", warnings)
+	}
+	if want := filepath.Join(dir, "data/test.db"); cfg.Storage.DB != want {
+		t.Errorf("Storage.DB = %q, ожидалось %q", cfg.Storage.DB, want)
+	}
+
+	if _, _, err := Load(filepath.Join(dir, "missing.yaml")); err == nil {
+		t.Error("Load несуществующего файла вернул nil-error")
+	}
+
+	bad := filepath.Join(dir, "bad.yaml")
+	if err := os.WriteFile(bad, []byte("city: [не закрыт"), 0o600); err != nil {
+		t.Fatal(err)
+	}
+	if _, _, err := Load(bad); err == nil {
+		t.Error("Load битого YAML вернул nil-error")
+	}
+}
+
+func contains(list []string, want string) bool {
+	for _, v := range list {
+		if v == want {
+			return true
+		}
+	}
+	return false
+}
diff --git a/parser/v2/internal/dedup/dedup.go b/parser/v2/internal/dedup/dedup.go
new file mode 100644
index 0000000..7de57a8
--- /dev/null
+++ b/parser/v2/internal/dedup/dedup.go
@@ -0,0 +1,13 @@
+// Package dedup — ключ идемпотентности сущности для дедупликации (R4,
+// V2-SPEC §10). Отдельный пакет ради границы: Ф2 зависит только от
+// normalize.Fingerprint, других функций дедупликации в Ф2 нет.
+package dedup
+
+import "evanora/parser/v2/internal/normalize"
+
+// EntityKey возвращает fingerprint-ключ сущности: normalize.Fingerprint.
+// Порядок и формат телефонов на ключ не влияют (R4): первый телефон —
+// лексикографический минимум по нормализованным номерам.
+func EntityKey(name, address string, phones []string) string {
+	return normalize.Fingerprint(name, address, phones)
+}
diff --git a/parser/v2/internal/dedup/dedup_test.go b/parser/v2/internal/dedup/dedup_test.go
new file mode 100644
index 0000000..bff7011
--- /dev/null
+++ b/parser/v2/internal/dedup/dedup_test.go
@@ -0,0 +1,35 @@
+package dedup
+
+import "testing"
+
+// Фикстуры Ф2: реальные карточки Шоколад (2ГИС) и Аймеди (Яндекс).
+const (
+	chocolateName    = "Шоколад"
+	chocolateAddress = "ул. Салиха Батыева, 17, офис 1007"
+	aimediName       = "Аймеди"
+	aimediAddress    = "село Усады, Счастливая ул., 11"
+)
+
+// TestEntityKeyChocolate проверяет ключ ЭКО на фикстуре Шоколада: значение
+// совпадает с эталоном v1 (FingerprintV1).
+func TestEntityKeyChocolate(t *testing.T) {
+	got := EntityKey(chocolateName, chocolateAddress, []string{"79172349313"})
+	if got != "07642b7cd6593a38a1a1652afbb1a0e0" {
+		t.Errorf("EntityKey(Шоколад) = %q, ожидалось %q",
+			got, "07642b7cd6593a38a1a1652afbb1a0e0")
+	}
+}
+
+// TestEntityKeyPhoneOrderAgnostic проверяет R4: перестановка телефонов в
+// списке не меняет ключ (первый телефон — лексикографический минимум).
+func TestEntityKeyPhoneOrderAgnostic(t *testing.T) {
+	phones := []string{"79297614777", "79033052390"}
+	want := EntityKey(aimediName, aimediAddress, phones)
+	if want == "" {
+		t.Fatal("EntityKey вернул пустой ключ")
+	}
+	if rev := EntityKey(aimediName, aimediAddress,
+		[]string{"79033052390", "79297614777"}); rev != want {
+		t.Errorf("EntityKey при перестановке телефонов = %q, ожидалось %q", rev, want)
+	}
+}
diff --git a/parser/v2/internal/export/export.go b/parser/v2/internal/export/export.go
new file mode 100644
index 0000000..ff2c449
--- /dev/null
+++ b/parser/v2/internal/export/export.go
@@ -0,0 +1,58 @@
+// Package export — контракты выгрузок v2 (V2-SPEC §7, R8): единая шапка CSV,
+// состав файлов и структура JSON статуса CLI. Пакет чистый: только данные,
+// записи файлов (Ф2) и выборка строк из store.Lead здесь нет — Lead из
+// internal/store лишь источник значений колонок (22 колонки v1 + 2 новые).
+//
+// Кодировка UTF-8, LF, разделитель «;» (§7); форматы значений — RECON §9.
+package export
+
+// CSVHeader — единая шапка всех 7 CSV выгрузок лидов (§7): 22 колонки v1
+// (RECON §9, дословно) + 2 новые в конец (last_review_at, branch_count).
+var CSVHeader = []string{
+	"name", "niche", "categories", "address", "district", "phone",
+	"socials", "bookings", "rating", "reviews", "tier", "why",
+	"site_yandex", "site_2gis", "yandex_url", "2gis_url",
+	"confidence", "score", "value", "kind", "solvency", "solvency_why",
+	"last_review_at", "branch_count",
+}
+
+// FileNames — состав файлов экспорта (§7), 13 штук; в summary.json попадает
+// как files относительно storage.export_dir (R7).
+var FileNames = []string{
+	"leads.csv", "tier_a.csv", "tier_b.csv", "tier_c.csv",
+	"single_source.csv", "incomplete.csv", "all_leads.csv",
+	"errors.csv", "ambiguous.csv",
+	"leads.json", "leads.jsonl", "site_briefs.jsonl", "summary.json",
+}
+
+// Status — JSON-вывод `scraper2 status` (R8, V2-SPEC §11). Порядок ключей —
+// по образцу summary.json; files в статус НЕ входит (R7/R8). finished_at —
+// null, пока прогон идёт.
+type Status struct {
+	City       string  `json:"city"`
+	Status     string  `json:"status"`
+	StartedAt  string  `json:"started_at"`
+	FinishedAt *string `json:"finished_at"` // null если идёт
+	Stats      Stats   `json:"stats"`
+}
+
+// Stats — сводка прогона: блок summary.json (§7) + счётчики проверок
+// site_checks/social_checks (только в статусе, в summary.json не входят).
+// Порядок полей — как в §11; sent_tg всегда 0 (R11, поле для совместимости).
+type Stats struct {
+	Orgs         int            `json:"orgs"`
+	OrgsYandex   int            `json:"orgs_yandex"`
+	Orgs2gis     int            `json:"orgs_2gis"`
+	Details      int            `json:"details"`
+	Leads        int            `json:"leads"`
+	Incomplete   int            `json:"incomplete"`
+	Single       int            `json:"single"`
+	TierA        int            `json:"tier_a"`
+	TierB        int            `json:"tier_b"`
+	TierC        int            `json:"tier_c"`
+	SentTg       int            `json:"sent_tg"` // всегда 0 (R11)
+	PendingJobs  int            `json:"pending_jobs"`
+	FailedJobs   int            `json:"failed_jobs"`
+	SiteChecks   map[string]int `json:"site_checks"`   // found/not_found/inconclusive/skipped
+	SocialChecks map[string]int `json:"social_checks"` // alive/dead/unchecked
+}
diff --git a/parser/v2/internal/export/export_test.go b/parser/v2/internal/export/export_test.go
new file mode 100644
index 0000000..a94fd57
--- /dev/null
+++ b/parser/v2/internal/export/export_test.go
@@ -0,0 +1,113 @@
+package export
+
+import (
+	"encoding/json"
+	"strings"
+	"testing"
+)
+
+// Эталонная шапка v1 (RECON §9, 22 колонки) вшита в тест независимой
+// строкой; эталонные файлы v1 в тестах НЕ читаются.
+const v1Header = "name;niche;categories;address;district;phone;socials;bookings;" +
+	"rating;reviews;tier;why;site_yandex;site_2gis;yandex_url;2gis_url;" +
+	"confidence;score;value;kind;solvency;solvency_why"
+
+// TestCSVHeader — контракт 24 колонок: 22 колонки v1 дословно (порядок и
+// написание — RECON §9), 2 новые в конец (V2-SPEC §7).
+func TestCSVHeader(t *testing.T) {
+	if len(CSVHeader) != 24 {
+		t.Fatalf("len(CSVHeader) = %d, ожидалось 24", len(CSVHeader))
+	}
+	if got := strings.Join(CSVHeader[0:22], ";"); got != v1Header {
+		t.Errorf("шапка v1 не совпадает с эталоном RECON §9:\n  %s\nожидалось:\n  %s", got, v1Header)
+	}
+	wantTail := []string{"last_review_at", "branch_count"}
+	for i, want := range wantTail {
+		if got := CSVHeader[22+i]; got != want {
+			t.Errorf("CSVHeader[%d] = %q, ожидалось %q", 22+i, got, want)
+		}
+	}
+}
+
+// TestFileNames — контракт состава файлов экспорта: 13 имён (V2-SPEC §7).
+func TestFileNames(t *testing.T) {
+	want := []string{
+		"leads.csv", "tier_a.csv", "tier_b.csv", "tier_c.csv",
+		"single_source.csv", "incomplete.csv", "all_leads.csv",
+		"errors.csv", "ambiguous.csv",
+		"leads.json", "leads.jsonl", "site_briefs.jsonl", "summary.json",
+	}
+	if len(FileNames) != len(want) {
+		t.Fatalf("len(FileNames) = %d, ожидалось %d", len(FileNames), len(want))
+	}
+	for i, name := range want {
+		if FileNames[i] != name {
+			t.Errorf("FileNames[%d] = %q, ожидалось %q", i, FileNames[i], name)
+		}
+	}
+}
+
+// TestStatusJSON — JSON статуса CLI (R8, V2-SPEC §11): ключи в snake_case,
+// порядок ключей — city, status, started_at, finished_at, stats; внутри stats
+// порядок по summary.json; finished_at — null при nil; sent_tg всегда 0.
+func TestStatusJSON(t *testing.T) {
+	finished := "2026-12-01T12:00:00Z"
+	st := Status{
+		City:       "kazan",
+		Status:     "finished",
+		StartedAt:  "2026-12-01T10:00:00Z",
+		FinishedAt: &finished,
+		Stats: Stats{
+			Orgs: 1, OrgsYandex: 2, Orgs2gis: 3, Details: 4, Leads: 5,
+			Incomplete: 6, Single: 7, TierA: 8, TierB: 9, TierC: 10,
+			SentTg: 0, PendingJobs: 11, FailedJobs: 12,
+			SiteChecks:   map[string]int{"found": 1, "not_found": 2, "inconclusive": 3, "skipped": 4},
+			SocialChecks: map[string]int{"alive": 1, "dead": 2, "unchecked": 3},
+		},
+	}
+	// Ключи map-ов json.Marshal сортирует лексикографически (детерминизм Go).
+	statsJSON := `{"orgs":1,"orgs_yandex":2,"orgs_2gis":3,"details":4,"leads":5,"incomplete":6,"single":7,"tier_a":8,"tier_b":9,"tier_c":10,"sent_tg":0,"pending_jobs":11,"failed_jobs":12,"site_checks":{"found":1,"inconclusive":3,"not_found":2,"skipped":4},"social_checks":{"alive":1,"dead":2,"unchecked":3}}`
+	want := `{"city":"kazan","status":"finished","started_at":"2026-12-01T10:00:00Z","finished_at":"2026-12-01T12:00:00Z","stats":` + statsJSON + `}`
+	b, err := json.Marshal(st)
+	if err != nil {
+		t.Fatalf("json.Marshal: %v", err)
+	}
+	if got := string(b); got != want {
+		t.Errorf("JSON статуса не совпадает с эталоном §11:\n  %s\nожидалось:\n  %s", got, want)
+	}
+}
+
+// TestStatusJSONZeroNil — нулевой Status: finished_at — null при nil,
+// присутствуют все обязательные ключи §11 (city, stats, site_checks,
+// social_checks), sent_tg — 0.
+func TestStatusJSONZeroNil(t *testing.T) {
+	b, err := json.Marshal(Status{})
+	if err != nil {
+		t.Fatalf("json.Marshal(Status{}): %v", err)
+	}
+	got := string(b)
+	for _, key := range []string{`"city":`, `"stats":`, `"site_checks":`, `"social_checks":`} {
+		if !strings.Contains(got, key) {
+			t.Errorf("JSON Status{} не содержит ключ %s: %s", key, got)
+		}
+	}
+	if !strings.Contains(got, `"sent_tg":0`) {
+		t.Errorf("JSON Status{} не содержит \"sent_tg\":0: %s", got)
+	}
+	if !strings.Contains(got, `"finished_at":null`) {
+		t.Errorf("JSON Status{} не содержит \"finished_at\":null при nil: %s", got)
+	}
+	// Порядок ключей верхнего уровня: city < status < started_at < finished_at < stats.
+	order := []string{`"city"`, `"status"`, `"started_at"`, `"finished_at"`, `"stats"`}
+	last := -1
+	for _, key := range order {
+		idx := strings.Index(got, key)
+		if idx < 0 {
+			t.Fatalf("JSON Status{} не содержит ключ %s: %s", key, got)
+		}
+		if idx < last {
+			t.Errorf("порядок ключей нарушен: %s после предыдущего: %s", key, got)
+		}
+		last = idx
+	}
+}
diff --git a/parser/v2/internal/match/match.go b/parser/v2/internal/match/match.go
new file mode 100644
index 0000000..5e6c763
--- /dev/null
+++ b/parser/v2/internal/match/match.go
@@ -0,0 +1,195 @@
+// Package match — матчинг yandex ↔ 2gis: таблица методов v1 (RECON §1/§6)
+// с детерминированным приоритетом V2-SPEC §3. Пакет чистый: потребляет
+// только internal/normalize и internal/store, I/O не выполняет.
+//
+// Таблица методов v1 (метод / статус / уверенность / условие; уверенности —
+// ФАКТ из бинарника v1, хардкодятся намеренно — это не значения score.yaml):
+//
+//	phone           matched    0.98       равен нормализованный телефон
+//	phone+near      matched    0.85       телефон равен, дистанция ≤500 м
+//	phone+far       ambiguous  0.60       телефон равен, дистанция ≤2000 м
+//	coords+name     matched    0.93       ≤coordMeters и Similarity ≥ nameThreshold
+//	coords+weakname has_site   0.84       ≤coordMeters, имена пересекаются по BrandKeys
+//	address+name    has_site   0.95/0.80  адреса равны; 0.95 при Similarity ≥
+//	                                      nameThreshold, иначе 0.80 (weakname)
+//	name+near       ambiguous  0.72       Similarity ≥ nameThreshold, дистанция ≤500 м
+//	(нет пары)      —          0          Method "", Status "" — в том числе
+//	                                      пустое нормализованное имя любой из
+//	                                      сторон (guard вырожденных записей)
+//
+// Приоритет методов (V2-SPEC §3): phone > coords+name > coords+weakname >
+// address+name > phone+near > name+near — берётся первый подходящий метод.
+// Рейтинг диспетчера (бриф Task 8) по противоречию RECON §1: при равенстве
+// телефонов phone (0.98, matched) срабатывает первым независимо от дистанции,
+// поэтому phone+near (0.85) и phone+far (0.60) в v2 недостижимы — в данных v1
+// это артефакты иного порядка проверки; строки сохранены в таблице, константах
+// и тестах как «сценарии v1-данных». Пороги coordMeters и nameThreshold —
+// аргументы (config v1: 40 м и 0.8); дистанционные пороги 500/2000 м —
+// константы v1 (RECON §1, ФАКТ).
+package match
+
+import (
+	"strings"
+
+	"evanora/parser/v2/internal/normalize"
+	"evanora/parser/v2/internal/store"
+)
+
+// Уверенности методов (RECON §1, ФАКТ бинарника v1).
+const (
+	ConfPhone           = 0.98 // phone
+	ConfPhoneNear       = 0.85 // phone+near — в v2 недостижим (перекрыт phone)
+	ConfPhoneFar        = 0.60 // phone+far — в v2 недостижим (перекрыт phone)
+	ConfCoordsName      = 0.93 // coords+name
+	ConfCoordsWeakname  = 0.84 // coords+weakname
+	ConfAddressName     = 0.95 // address+name, Similarity ≥ nameThreshold
+	ConfAddressNameWeak = 0.80 // address+name, слабое имя (BrandKeys)
+	ConfNameNear        = 0.72 // name+near
+)
+
+// Дистанционные пороги v1 (RECON §1, ФАКТ): NearMeters — граница name+near;
+// FarMeters принадлежит недостижимой в v2 строке phone+far и сохранён для
+// полноты таблицы v1.
+const (
+	NearMeters = 500.0
+	FarMeters  = 2000.0
+)
+
+// Статусы матчинга (колонка status в matches, RECON §1).
+const (
+	StatusMatched   = "matched"
+	StatusHasSite   = "has_site"
+	StatusAmbiguous = "ambiguous"
+)
+
+// Имена методов (колонка method в matches, RECON §1).
+const (
+	MethodPhone          = "phone"
+	MethodPhoneNear      = "phone+near" // в v2 недостижим (перекрыт phone)
+	MethodPhoneFar       = "phone+far"  // в v2 недостижим (перекрыт phone)
+	MethodCoordsName     = "coords+name"
+	MethodCoordsWeakname = "coords+weakname"
+	MethodAddressName    = "address+name"
+	MethodNameNear       = "name+near"
+)
+
+// BrandKeys — 28 слов-ключей бренда из бинарника v1 (RECON §6, дословно):
+// сначала русские, затем английские; используются для слабого сравнения
+// имён (weakname).
+var BrandKeys = []string{
+	"салон", "студия", "центр", "клиника", "барбершоп", "медицинский",
+	"красоты", "красота", "сервис", "кабинет", "мастерская", "школа",
+	"магазин", "компания", "сеть", "филиал",
+	"beauty", "studio", "salon", "clinic", "center", "barbershop",
+	"barber", "spa", "medical", "service", "group", "company",
+}
+
+// Result — итог сравнения пары организаций; попадает в store.Match для
+// записи в matches. Нулевое значение («нет пары») — Method "", Status "",
+// Confidence 0.
+type Result struct {
+	Confidence float64
+	Method     string
+	Status     string
+}
+
+// Score сравнивает две организации и возвращает первый подходящий метод по
+// приоритету V2-SPEC §3: phone > coords+name > coords+weakname >
+// address+name > (phone+near, phone+far — перекрыты phone) > name+near.
+// coordMeters — порог точных координат (config matching.coord_meters, v1: 40),
+// nameThreshold — порог Similarity имён (matching.name_threshold, v1: 0.8);
+// дистанционная и именная границы включительные (≤ и ≥).
+func Score(a, b store.Org, coordMeters int, nameThreshold float64) Result {
+	if phonesEqual(a, b) {
+		// Равенство нормализованных телефонов — метод phone (0.98,
+		// matched) при любой дистанции; строки phone+near/phone+far
+		// таблицы v1 при этом перекрыты (см. доккомментарий пакета).
+		return Result{Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched}
+	}
+
+	nameA, nameB := nameOf(a), nameOf(b)
+	// Guard вырожденных записей: пустое нормализованное имя любой из
+	// сторон не даёт имя-зависимых методов — иначе Similarity("", "") == 1
+	// (задокументировано в normalize) давал ложные coords+name/name+near
+	// для безымянных пар (ревью Task 8, Critical). Phone-ветка выше —
+	// равенство телефонов от имён не зависит.
+	if nameA == "" || nameB == "" {
+		return Result{}
+	}
+	sim := normalize.Similarity(nameA, nameB)
+	strong := sim >= nameThreshold
+	weak := sharesBrandKey(nameA, nameB)
+	dist := normalize.DistanceMeters(a.Lat, a.Lon, b.Lat, b.Lon)
+
+	switch {
+	case dist <= float64(coordMeters) && strong:
+		return Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched}
+	case dist <= float64(coordMeters) && weak:
+		return Result{Confidence: ConfCoordsWeakname, Method: MethodCoordsWeakname, Status: StatusHasSite}
+	case addressOf(a) != "" && addressOf(a) == addressOf(b) && (strong || weak):
+		// address+name: адреса равны и имена совпадают сильно (Similarity
+		// ≥ порога → 0.95) или слабо (общий brandKey → 0.80).
+		if strong {
+			return Result{Confidence: ConfAddressName, Method: MethodAddressName, Status: StatusHasSite}
+		}
+		return Result{Confidence: ConfAddressNameWeak, Method: MethodAddressName, Status: StatusHasSite}
+	case dist <= NearMeters && strong:
+		return Result{Confidence: ConfNameNear, Method: MethodNameNear, Status: StatusAmbiguous}
+	}
+	return Result{} // пары нет
+}
+
+// nameOf возвращает нормализованное имя: поле NameNorm, а при пустом —
+// normalize.Name (поля могут прийти без преднормализации).
+func nameOf(o store.Org) string {
+	if o.NameNorm != "" {
+		return o.NameNorm
+	}
+	return normalize.Name(o.Name)
+}
+
+// addressOf — нормализованный адрес: поле AddressNorm, а при пустом —
+// normalize.Address.
+func addressOf(o store.Org) string {
+	if o.AddressNorm != "" {
+		return o.AddressNorm
+	}
+	return normalize.Address(o.Address)
+}
+
+// phonesEqual сообщает, что у организаций есть общий непустой нормализованный
+// телефон. Элементы Org.Phones (в БД — JSON-массив, RECON §1) могут прийти в
+// любом формате, поэтому прогоняются через normalize.Phones (Phone на каждое
+// значение, разделитель — запятая).
+func phonesEqual(a, b store.Org) bool {
+	setA := phoneSet(a.Phones)
+	if len(setA) == 0 {
+		return false
+	}
+	for _, v := range normalize.Phones(strings.Join(b.Phones, ",")) {
+		if _, ok := setA[v]; ok {
+			return true
+		}
+	}
+	return false
+}
+
+// phoneSet собирает множество непустых нормализованных телефонов списка.
+func phoneSet(raw []string) map[string]struct{} {
+	set := make(map[string]struct{}, len(raw))
+	for _, v := range normalize.Phones(strings.Join(raw, ",")) {
+		set[v] = struct{}{}
+	}
+	return set
+}
+
+// sharesBrandKey — слабое сравнение имён (weakname, RECON §6): в обоих
+// нормализованных именах встречается одно и то же слово-ключ из BrandKeys.
+func sharesBrandKey(nameA, nameB string) bool {
+	for _, key := range BrandKeys {
+		if strings.Contains(nameA, key) && strings.Contains(nameB, key) {
+			return true
+		}
+	}
+	return false
+}
diff --git a/parser/v2/internal/match/match_test.go b/parser/v2/internal/match/match_test.go
new file mode 100644
index 0000000..9620593
--- /dev/null
+++ b/parser/v2/internal/match/match_test.go
@@ -0,0 +1,414 @@
+package match
+
+import (
+	"math"
+	"testing"
+
+	"evanora/parser/v2/internal/normalize"
+	"evanora/parser/v2/internal/store"
+)
+
+// latDelta — смещение широты в градусах, дающее по меридиану дистанцию
+// meters в метрах (радиус Земли 6371000 м — как в формуле хаверсина
+// normalize.DistanceMeters).
+func latDelta(meters float64) float64 {
+	return meters / 6371000 * 180 / math.Pi
+}
+
+// org строит организацию с преднормализованными именем и адресом — как их
+// заполняет пайплайн v2 (столбцы name_norm/address_norm).
+func org(name, address string, lat, lon float64, phones []string) store.Org {
+	return store.Org{
+		Name:        name,
+		NameNorm:    normalize.Name(name),
+		Address:     address,
+		AddressNorm: normalize.Address(address),
+		Lat:         lat,
+		Lon:         lon,
+		Phones:      phones,
+	}
+}
+
+// TestScoreTable — таблица методов v1 (RECON §1) по одной строке, приоритет
+// V2-SPEC §3, пороги по умолчанию из config v1: coord_meters=40,
+// name_threshold=0.8.
+func TestScoreTable(t *testing.T) {
+	const (
+		coordMeters   = 40
+		nameThreshold = 0.8
+	)
+	base := [2]float64{55.79, 49.13} // Казань
+
+	tests := []struct {
+		name string
+		a, b store.Org
+		want Result
+	}{
+		{
+			// Строка phone: равен нормализованный телефон — matched 0.98
+			// при любой дистанции (здесь 2500 м, имена/адреса разные).
+			name: "phone: равный телефон, 2500 м — matched 0.98",
+			a:    org("Шоколад", "ул. Баумана, 1", base[0], base[1], []string{"79001234567"}),
+			b:    org("Шоколадка", "ул. Пушкина, 7", base[0]+latDelta(2500), base[1], []string{"+7 (900) 123-45-67"}),
+			want: Result{Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched},
+		},
+		{
+			// Строка coords+name: ≤40 м и Similarity ≥ порога — matched 0.93.
+			name: "coords+name: одна точка, одинаковые имена",
+			a:    org("Барбершоп Топ Ган", "ул. Баумана, 1", base[0], base[1], nil),
+			b:    org("Барбершоп Топ Ган", "ул. Пушкина, 7", base[0], base[1], nil),
+			want: Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched},
+		},
+		{
+			// Строка coords+weakname: ≤40 м, имена слабые (общий brandKey
+			// «салон», Similarity 6/11 ≈ 0.55 < 0.8) — has_site 0.84.
+			name: "coords+weakname: одна точка, общий brandKey",
+			a:    org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], nil),
+			b:    org("Салон Борис", "ул. Пушкина, 7", base[0], base[1], nil),
+			want: Result{Confidence: ConfCoordsWeakname, Method: MethodCoordsWeakname, Status: StatusHasSite},
+		},
+		{
+			// Строка address+name (сильное имя): адреса равны, Similarity 1
+			// ≥ порога, координаты далеко — has_site 0.95.
+			name: "address+name: равный адрес, сильное имя — 0.95",
+			a:    org("Студия Флора", "ул. Баумана, 1", base[0], base[1], nil),
+			b:    org("Студия Флора", "ул. Баумана, 1", base[0]+latDelta(2500), base[1], nil),
+			want: Result{Confidence: ConfAddressName, Method: MethodAddressName, Status: StatusHasSite},
+		},
+		{
+			// Строка address+name (слабое имя): адреса равны, имена слабые
+			// (общий brandKey, Similarity < 0.8) — has_site 0.80.
+			name: "address+name: равный адрес, слабое имя — 0.80",
+			a:    org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], nil),
+			b:    org("Салон Борис", "ул. Баумана, 1", base[0]+latDelta(2500), base[1], nil),
+			want: Result{Confidence: ConfAddressNameWeak, Method: MethodAddressName, Status: StatusHasSite},
+		},
+		{
+			// Строка name+near: Similarity ≥ порога, 300 м (>40, ≤500),
+			// адреса разные — ambiguous 0.72.
+			name: "name+near: сильное имя, 300 м — ambiguous 0.72",
+			a:    org("Студия Флора", "ул. Баумана, 1", base[0], base[1], nil),
+			b:    org("Студия Флора", "ул. Пушкина, 7", base[0]+latDelta(300), base[1], nil),
+			want: Result{Confidence: ConfNameNear, Method: MethodNameNear, Status: StatusAmbiguous},
+		},
+		{
+			// Строка «нет пары»: имена без brandKey и с Similarity < 0.8,
+			// адреса разные, 2500 м — Method "", Status "", Confidence 0.
+			name: "нет пары: ничего не подходит",
+			a:    org("Флорис", "ул. Баумана, 1", base[0], base[1], nil),
+			b:    org("Флора", "ул. Пушкина, 7", base[0]+latDelta(2500), base[1], nil),
+			want: Result{},
+		},
+		// Сценарии v1-данных (RECON §1): в v1 существовали строки
+		// phone+near (0.85, ≤500 м) и phone+far (0.60, ≤2000 м) при равном
+		// телефоне. По приоритету V2-SPEC §3 телефон (0.98, matched)
+		// срабатывает первым, поэтому в v2 эти методы недостижимы —
+		// Score возвращает phone независимо от дистанции (рейтинг
+		// диспетчера, бриф Task 8).
+		{
+			name: "v1-сценарий phone+near: равный телефон, 300 м → перекрыт phone",
+			a:    org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], []string{"79001234567"}),
+			b:    org("Салон Алиса", "ул. Баумана, 1", base[0]+latDelta(300), base[1], []string{"89001234567"}),
+			want: Result{Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched},
+		},
+		{
+			name: "v1-сценарий phone+far: равный телефон, 1500 м → перекрыт phone",
+			a:    org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], []string{"79001234567"}),
+			b:    org("Салон Борис", "ул. Пушкина, 7", base[0]+latDelta(1500), base[1], []string{"79001234567"}),
+			want: Result{Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched},
+		},
+	}
+	for _, tt := range tests {
+		t.Run(tt.name, func(t *testing.T) {
+			got := Score(tt.a, tt.b, coordMeters, nameThreshold)
+			if got != tt.want {
+				t.Errorf("Score = %+v, ожидалось %+v", got, tt.want)
+			}
+		})
+	}
+}
+
+// TestScoreDistanceBoundaries — границы дистанции coords-методов (порог
+// включительный: ≤ coordMeters), падение в слабые/нижние методы и то, что
+// порог coordMeters берётся из аргумента, а не из кода.
+func TestScoreDistanceBoundaries(t *testing.T) {
+	const nameThreshold = 0.8
+	base := [2]float64{55.79, 49.13}
+	identical := "Барбершоп Топ Ган"
+
+	tests := []struct {
+		name        string
+		a, b        store.Org
+		coordMeters int
+		want        Result
+	}{
+		{
+			// Ровно coordMeters — граница включительная → coords+name.
+			name:        "ровно 40 м — coords+name",
+			a:           org(identical, "ул. Баумана, 1", base[0], base[1], nil),
+			b:           org(identical, "ул. Пушкина, 7", base[0]+latDelta(40), base[1], nil),
+			coordMeters: 40,
+			want:        Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched},
+		},
+		{
+			// coordMeters+0.1 — вне coords-порога; сильное имя падает в
+			// name+near (≤500 м).
+			name:        "40.1 м, сильное имя — name+near",
+			a:           org(identical, "ул. Баумана, 1", base[0], base[1], nil),
+			b:           org(identical, "ул. Пушкина, 7", base[0]+latDelta(40.1), base[1], nil),
+			coordMeters: 40,
+			want:        Result{Confidence: ConfNameNear, Method: MethodNameNear, Status: StatusAmbiguous},
+		},
+		{
+			// coordMeters+0.1 со слабым именем — coords+weakname
+			// недостижим (дистанция вне порога), пары нет: адреса разные,
+			// name+near требует сильного имени.
+			name:        "40.1 м, слабое имя без сильного — нет пары",
+			a:           org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], nil),
+			b:           org("Салон Борис", "ул. Пушкина, 7", base[0]+latDelta(40.1), base[1], nil),
+			coordMeters: 40,
+			want:        Result{},
+		},
+		{
+			// coordMeters — аргумент: при пороге 100 дистанция 99.9 м всё
+			// ещё coords+name.
+			name:        "coordMeters=100: 99.9 м — coords+name",
+			a:           org(identical, "ул. Баумана, 1", base[0], base[1], nil),
+			b:           org(identical, "ул. Пушкина, 7", base[0]+latDelta(99.9), base[1], nil),
+			coordMeters: 100,
+			want:        Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched},
+		},
+		{
+			// coordMeters — аргумент: при пороге 10 дистанция 40 м уже
+			// вне coords-порога (сильное имя, разные адреса → name+near).
+			name:        "coordMeters=10: 40 м — name+near",
+			a:           org(identical, "ул. Баумана, 1", base[0], base[1], nil),
+			b:           org(identical, "ул. Пушкина, 7", base[0]+latDelta(40), base[1], nil),
+			coordMeters: 10,
+			want:        Result{Confidence: ConfNameNear, Method: MethodNameNear, Status: StatusAmbiguous},
+		},
+		{
+			// Ровно 500 м — граница name+near включительная.
+			name:        "ровно 500 м, сильное имя — name+near",
+			a:           org(identical, "ул. Баумана, 1", base[0], base[1], nil),
+			b:           org(identical, "ул. Пушкина, 7", base[0]+latDelta(500), base[1], nil),
+			coordMeters: 40,
+			want:        Result{Confidence: ConfNameNear, Method: MethodNameNear, Status: StatusAmbiguous},
+		},
+		{
+			// 500.1 м — вне name+near, при разных адресах пары нет.
+			name:        "500.1 м, сильное имя — нет пары",
+			a:           org(identical, "ул. Баумана, 1", base[0], base[1], nil),
+			b:           org(identical, "ул. Пушкина, 7", base[0]+latDelta(500.1), base[1], nil),
+			coordMeters: 40,
+			want:        Result{},
+		},
+		{
+			// Равный телефон и 2500 м (>2000 м — строка в RECON §1 даже
+			// не описана): приоритет §3 ставит phone первым, дистанция не
+			// влияет.
+			name:        "2500 м, равный телефон — phone",
+			a:           org(identical, "ул. Баумана, 1", base[0], base[1], []string{"79001234567"}),
+			b:           org(identical, "ул. Пушкина, 7", base[0]+latDelta(2500), base[1], []string{"79001234567"}),
+			coordMeters: 40,
+			want:        Result{Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched},
+		},
+	}
+	for _, tt := range tests {
+		t.Run(tt.name, func(t *testing.T) {
+			got := Score(tt.a, tt.b, tt.coordMeters, nameThreshold)
+			if got != tt.want {
+				t.Errorf("Score = %+v, ожидалось %+v", got, tt.want)
+			}
+		})
+	}
+}
+
+// TestScoreNameThresholdBoundary — граница Similarity включительная
+// (≥ nameThreshold): пара имён «флора»/«флорб» даёт ровно 1-1/5 = 0.8
+// Левенштейна по рунам. Порог, вычисленный той же функцией normalize.Similarity,
+// проходит; следующий за ним double — уже нет. Weakname при Similarity ниже
+// порога уводит в coords+weakname (падение в слабые).
+func TestScoreNameThresholdBoundary(t *testing.T) {
+	base := [2]float64{55.79, 49.13}
+	sim := normalize.Similarity("флора", "флорб") // ровно 0.8
+
+	tests := []struct {
+		name          string
+		a, b          store.Org
+		nameThreshold float64
+		want          Result
+	}{
+		{
+			name:          "Similarity == nameThreshold — coords+name",
+			a:             org("Флора", "ул. Баумана, 1", base[0], base[1], nil),
+			b:             org("Флорб", "ул. Пушкина, 7", base[0], base[1], nil),
+			nameThreshold: sim,
+			want:          Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched},
+		},
+		{
+			name:          "Similarity < nameThreshold на один ulp — нет coords+name",
+			a:             org("Флора", "ул. Баумана, 1", base[0], base[1], nil),
+			b:             org("Флорб", "ул. Пушкина, 7", base[0], base[1], nil),
+			nameThreshold: math.Nextafter(sim, math.Inf(1)),
+			want:          Result{}, // без brandKey и адреса пары нет
+		},
+		{
+			name:          "Similarity ниже порога с общим brandKey — coords+weakname",
+			a:             org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], nil),
+			b:             org("Салон Борис", "ул. Пушкина, 7", base[0], base[1], nil),
+			nameThreshold: 0.8, // 6/11 ≈ 0.55 < 0.8
+			want:          Result{Confidence: ConfCoordsWeakname, Method: MethodCoordsWeakname, Status: StatusHasSite},
+		},
+	}
+	for _, tt := range tests {
+		t.Run(tt.name, func(t *testing.T) {
+			got := Score(tt.a, tt.b, 40, tt.nameThreshold)
+			if got != tt.want {
+				t.Errorf("Score = %+v, ожидалось %+v", got, tt.want)
+			}
+		})
+	}
+}
+
+// TestScoreNormalizesRawFields — поля без преднормализации: Score сам
+// вызывает normalize.Name/normalize.Address, если NameNorm/AddressNorm пусты.
+func TestScoreNormalizesRawFields(t *testing.T) {
+	a := store.Org{Name: `Салон «Алиса»`, Address: "ул. Баумана, 1", Lat: 55.79, Lon: 49.13}
+	b := store.Org{Name: "Салон Алиса", Address: "Баумана 1", Lat: 55.79, Lon: 49.13}
+	want := Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched}
+	if got := Score(a, b, 40, 0.8); got != want {
+		t.Errorf("Score = %+v, ожидалось %+v", got, want)
+	}
+}
+
+// TestScorePhoneNormalization — телефоны сравниваются после normalize.Phone:
+// «8-900…» и «+7 (900)…» дают один номер.
+func TestScorePhoneNormalization(t *testing.T) {
+	base := [2]float64{55.79, 49.13}
+	a := org("Флорис", "ул. Баумана, 1", base[0], base[1], []string{"8-900-123-45-67"})
+	b := org("Флора", "ул. Пушкина, 7", base[0]+latDelta(2500), base[1], []string{"+7 (900) 123-45-67"})
+	want := Result{Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched}
+	if got := Score(a, b, 40, 0.8); got != want {
+		t.Errorf("Score = %+v, ожидалось %+v", got, want)
+	}
+}
+
+// TestScoreEmptyPhones — пустые/некорректные телефоны не дают метода phone:
+// пара определяется остальными методами (здесь — coords+name).
+func TestScoreEmptyPhones(t *testing.T) {
+	base := [2]float64{55.79, 49.13}
+	a := org("Барбершоп Топ Ган", "ул. Баумана, 1", base[0], base[1], []string{""})
+	b := org("Барбершоп Топ Ган", "ул. Пушкина, 7", base[0], base[1], []string{"abc"})
+	want := Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched}
+	if got := Score(a, b, 40, 0.8); got != want {
+		t.Errorf("Score = %+v, ожидалось %+v", got, want)
+	}
+}
+
+// TestScoreAddressEmptyGuard — пустые адреса (после нормализации) не дают
+// address+name, даже если «равны» (оба пустые).
+func TestScoreAddressEmptyGuard(t *testing.T) {
+	base := [2]float64{55.79, 49.13}
+	a := org("Флорис", "", base[0], base[1], nil)
+	b := org("Флора", "", base[0]+latDelta(2500), base[1], nil)
+	if got := Score(a, b, 40, 0.8); got != (Result{}) {
+		t.Errorf("Score = %+v, ожидался нулевой Result", got)
+	}
+}
+
+// TestScoreEmptyNamesGuard — guard вырожденных записей: пустое нормализован-
+// ное имя любой из сторон не даёт имя-зависимых методов. Без guard они
+// появлялись из-за Similarity("", "") == 1 (задокументировано в normalize)
+// и DistanceMeters(0,0,0,0) == 0: Score(Org{}, Org{}) давал ложный
+// coords+name 0.93 (ревью Task 8, Critical).
+func TestScoreEmptyNamesGuard(t *testing.T) {
+	base := [2]float64{55.79, 49.13}
+
+	// Две пустые Org: без guard — coords+name 0.93/matched.
+	if got := Score(store.Org{}, store.Org{}, 40, 0.8); got != (Result{}) {
+		t.Errorf("Score(Org{}, Org{}) = %+v, ожидался нулевой Result", got)
+	}
+
+	// Две безымянные Org на ~300 м: без guard — name+near 0.72/ambiguous.
+	a := store.Org{Name: "   ", Address: "ул. Баумана, 1", Lat: base[0], Lon: base[1]}
+	b := store.Org{Name: "«»", Address: "ул. Пушкина, 7", Lat: base[0] + latDelta(300), Lon: base[1]}
+	if got := Score(a, b, 40, 0.8); got != (Result{}) {
+		t.Errorf("Score(безымянные, 300 м) = %+v, ожидался нулевой Result", got)
+	}
+
+	// Равный телефон при пустых именах — phone-ветка выше guard'а и имён
+	// не касается: phone 0.98/matched сохраняется.
+	ph := []string{"79001234567"}
+	if got := Score(store.Org{Phones: ph}, store.Org{Phones: []string{"8-900-123-45-67"}}, 40, 0.8); got != (Result{
+		Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched,
+	}) {
+		t.Errorf("Score(пустые имена, равный телефон) = %+v, ожидался phone", got)
+	}
+}
+
+// TestScoreSymmetric — Score симметричен: перестановка аргументов не меняет
+// результат (все условия таблицы симметричны).
+func TestScoreSymmetric(t *testing.T) {
+	base := [2]float64{55.79, 49.13}
+	a := org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], []string{"79001234567"})
+	b := org("Салон Борис", "ул. Пушкина, 7", base[0]+latDelta(300), base[1], []string{"8-900-123-45-67"})
+	if x, y := Score(a, b, 40, 0.8), Score(b, a, 40, 0.8); x != y {
+		t.Errorf("Score несимметричен: %+v != %+v", x, y)
+	}
+}
+
+// TestV1Constants — константы уверенности, порогов и имён методов — ФАКТ
+// бинарника v1 (RECON §1/§6), хардкод намеренный (это не score.yaml).
+func TestV1Constants(t *testing.T) {
+	conf := []struct {
+		name string
+		got  float64
+		want float64
+	}{
+		{"phone", ConfPhone, 0.98},
+		{"phone+near", ConfPhoneNear, 0.85},
+		{"phone+far", ConfPhoneFar, 0.60},
+		{"coords+name", ConfCoordsName, 0.93},
+		{"coords+weakname", ConfCoordsWeakname, 0.84},
+		{"address+name", ConfAddressName, 0.95},
+		{"address+name weak", ConfAddressNameWeak, 0.80},
+		{"name+near", ConfNameNear, 0.72},
+	}
+	for _, c := range conf {
+		if c.got != c.want {
+			t.Errorf("%s: confidence %v, ожидалось %v", c.name, c.got, c.want)
+		}
+	}
+	if MethodPhone != "phone" || MethodPhoneNear != "phone+near" ||
+		MethodPhoneFar != "phone+far" || MethodCoordsName != "coords+name" ||
+		MethodCoordsWeakname != "coords+weakname" || MethodAddressName != "address+name" ||
+		MethodNameNear != "name+near" {
+		t.Error("имена методов отличаются от таблицы RECON §1")
+	}
+	if StatusMatched != "matched" || StatusHasSite != "has_site" || StatusAmbiguous != "ambiguous" {
+		t.Error("статусы отличаются от RECON §1")
+	}
+	if NearMeters != 500 || FarMeters != 2000 {
+		t.Errorf("пороги дистанции v1: %v/%v, ожидалось 500/2000", NearMeters, FarMeters)
+	}
+}
+
+// TestBrandKeys — 28 слов из RECON §6 дословно.
+func TestBrandKeys(t *testing.T) {
+	want := []string{
+		"салон", "студия", "центр", "клиника", "барбершоп", "медицинский",
+		"красоты", "красота", "сервис", "кабинет", "мастерская", "школа",
+		"магазин", "компания", "сеть", "филиал",
+		"beauty", "studio", "salon", "clinic", "center", "barbershop",
+		"barber", "spa", "medical", "service", "group", "company",
+	}
+	if len(BrandKeys) != len(want) {
+		t.Fatalf("len(BrandKeys) = %d, ожидалось %d", len(BrandKeys), len(want))
+	}
+	for i, w := range want {
+		if BrandKeys[i] != w {
+			t.Errorf("BrandKeys[%d] = %q, ожидалось %q", i, BrandKeys[i], w)
+		}
+	}
+}
diff --git a/parser/v2/internal/normalize/normalize.go b/parser/v2/internal/normalize/normalize.go
new file mode 100644
index 0000000..8145987
--- /dev/null
+++ b/parser/v2/internal/normalize/normalize.go
@@ -0,0 +1,330 @@
+// Package normalize — чистые нормализаторы полей v1 и канонизация ключей
+// идемпотентности v2.
+//
+// Формулы Name/Address/Phone/Fingerprint восстановлены из бинарника v1
+// (RECON §2, дизассемблировано), классификация ссылок — RECON §5. Пакет не
+// выполняет I/O и не зависит от других пакетов проекта.
+package normalize
+
+import (
+	"crypto/sha256"
+	"encoding/hex"
+	"math"
+	"net/url"
+	"regexp"
+	"strings"
+	"unicode"
+)
+
+var (
+	// nonDigit — \D+ из v1 Phone: всё, кроме ASCII-цифр.
+	nonDigit = regexp.MustCompile(`\D+`)
+	// spaces — \s+ из v1 Name/Address/Clean.
+	spaces = regexp.MustCompile(`\s+`)
+)
+
+// nameStopWords — стоп-слова Name (слайс из бинарника v1, RECON §2).
+var nameStopWords = map[string]struct{}{
+	"ооо":  {},
+	"оао":  {},
+	"зао":  {},
+	"пао":  {},
+	"ао":   {},
+	"ип":   {},
+	"нко":  {},
+	"фгуп": {},
+	"муп":  {},
+	"гуп":  {},
+}
+
+// nameQuotesReplacer заменяет кавычки на пробел до посимвольной чистки.
+var nameQuotesReplacer = strings.NewReplacer(
+	"«", " ",
+	"»", " ",
+	`"`, " ",
+	"'", " ",
+	"`", " ",
+)
+
+// addressPairs — 24 пары-синонима Address (RECON §2), каждая → " ".
+var addressPairs = []string{
+	"республика татарстан", "казань", "г.", "ул.", "улица", "пр.",
+	"проспект", "пер.", "переулок", "б-р", "бульвар", "ш.", "шоссе",
+	"наб.", "набережная", "пл.", "площадь", "проезд", "тупик", "аллея",
+	"д.", "корп.", "стр.", "литер",
+}
+
+// addressReplacer — один Replacer на все пары (порядок как в RECON §2).
+var addressReplacer = newReplacer(addressPairs, " ")
+
+// newReplacer строит strings.Replacer: каждый элемент old заменяется на repl.
+func newReplacer(old []string, repl string) *strings.Replacer {
+	pairs := make([]string, 0, len(old)*2)
+	for _, s := range old {
+		pairs = append(pairs, s, repl)
+	}
+	return strings.NewReplacer(pairs...)
+}
+
+// Name нормализует имя по формуле v1 (RECON §2):
+// TrimSpace → lower → ё→е → кавычки → пробел → не-буква/цифра → пробел →
+// Fields → удалить стоп-слова → Join → \s+ → " ".
+func Name(s string) string {
+	s = strings.TrimSpace(s)
+	s = strings.ToLower(s)
+	s = strings.ReplaceAll(s, "ё", "е")
+	s = nameQuotesReplacer.Replace(s)
+	s = keepLettersDigits(s)
+
+	fields := strings.Fields(s)
+	words := make([]string, 0, len(fields))
+	for _, f := range fields {
+		if _, stop := nameStopWords[f]; stop {
+			continue
+		}
+		words = append(words, f)
+	}
+	return spaces.ReplaceAllString(strings.Join(words, " "), " ")
+}
+
+// Address нормализует адрес по формуле v1 (RECON §2): как Name, но перед
+// посимвольной чисткой 24 пары-синонима заменяются пробелом, стоп-слов нет.
+func Address(s string) string {
+	s = strings.TrimSpace(s)
+	s = strings.ToLower(s)
+	s = strings.ReplaceAll(s, "ё", "е")
+	s = addressReplacer.Replace(s)
+	s = keepLettersDigits(s)
+	return spaces.ReplaceAllString(strings.TrimSpace(s), " ")
+}
+
+// keepLettersDigits оставляет буквы и цифры Unicode, остальное меняет на
+// пробел (посимвольная чистка v1).
+func keepLettersDigits(s string) string {
+	var b strings.Builder
+	b.Grow(len(s))
+	for _, r := range s {
+		if unicode.IsLetter(r) || unicode.IsDigit(r) {
+			b.WriteRune(r)
+		} else {
+			b.WriteRune(' ')
+		}
+	}
+	return b.String()
+}
+
+// Phone нормализует телефон по формуле v1 (RECON §2): \D+ → ""; 11 цифр с
+// первой 7|8 → «7»+хвост10; 12 цифр и первые «77» → срез первой «7»;
+// 10 цифр → «7»+номер; иначе пустая строка.
+func Phone(s string) string {
+	d := nonDigit.ReplaceAllString(s, "")
+	switch {
+	case len(d) == 11 && (d[0] == '7' || d[0] == '8'):
+		return "7" + d[1:]
+	case len(d) == 12 && strings.HasPrefix(d, "77"):
+		return d[1:]
+	case len(d) == 10:
+		return "7" + d
+	}
+	return ""
+}
+
+// Phones разбирает строку телефонов источника: разделитель — запятая (как в v1
+// Fingerprint), каждое значение нормализуется Phone, мусор выбрасывается.
+func Phones(raw string) []string {
+	parts := strings.Split(raw, ",")
+	out := make([]string, 0, len(parts))
+	for _, p := range parts {
+		if v := Phone(p); v != "" {
+			out = append(out, v)
+		}
+	}
+	return out
+}
+
+// Unique убирает повторы, сохраняя порядок первого вхождения.
+func Unique(ss []string) []string {
+	seen := make(map[string]struct{}, len(ss))
+	out := make([]string, 0, len(ss))
+	for _, s := range ss {
+		if _, ok := seen[s]; ok {
+			continue
+		}
+		seen[s] = struct{}{}
+		out = append(out, s)
+	}
+	return out
+}
+
+// Similarity — нормированное расстояние Левенштейна: 1 - dist/maxLen,
+// по рунам. Выбор v2: формула v1 не восстановлена, сверка на Ф7 в PARITY.
+// Обе пустые строки дают 1.
+func Similarity(a, b string) float64 {
+	ra, rb := []rune(a), []rune(b)
+	maxLen := len(ra)
+	if len(rb) > maxLen {
+		maxLen = len(rb)
+	}
+	if maxLen == 0 {
+		return 1
+	}
+	return 1 - float64(levenshtein(ra, rb))/float64(maxLen)
+}
+
+// levenshtein считает расстояние редактирования по рунам (две строки DP).
+func levenshtein(a, b []rune) int {
+	if len(a) == 0 {
+		return len(b)
+	}
+	if len(b) == 0 {
+		return len(a)
+	}
+	prev := make([]int, len(b)+1)
+	curr := make([]int, len(b)+1)
+	for j := range prev {
+		prev[j] = j
+	}
+	for i := 1; i <= len(a); i++ {
+		curr[0] = i
+		for j := 1; j <= len(b); j++ {
+			cost := 1
+			if a[i-1] == b[j-1] {
+				cost = 0
+			}
+			curr[j] = min3(prev[j]+1, curr[j-1]+1, prev[j-1]+cost)
+		}
+		prev, curr = curr, prev
+	}
+	return prev[len(b)]
+}
+
+// min3 возвращает минимум из трёх значений.
+func min3(a, b, c int) int {
+	m := a
+	if b < m {
+		m = b
+	}
+	if c < m {
+		m = c
+	}
+	return m
+}
+
+// Fingerprint — канонизация R4: firstPhone — лексикографический минимум по
+// нормализованным телефонам (входные телефоны прогоняются через Phone;
+// V2-SPEC §4), поэтому ни формат, ни порядок списка не влияют на ключ.
+// Формула хэша — та же, что v1 (FingerprintV1).
+func Fingerprint(name, address string, phones []string) string {
+	first := ""
+	for _, p := range phones {
+		if v := Phone(p); v != "" && (first == "" || v < first) {
+			first = v
+		}
+	}
+	return FingerprintV1(name, address, first)
+}
+
+// FingerprintV1 — формула v1 (RECON §2) без фолбэков:
+// hex(sha256(Name(name)+"|"+Address(address)+"|"+Phone(firstPhone))[0:16]),
+// 32 hex-символа. firstPhoneRaw — первый телефон источника (до нормализации).
+// Вырожденный вход (все части пусты) даёт sha256("||") — детерминированно.
+func FingerprintV1(name, address, firstPhoneRaw string) string {
+	src := strings.Join([]string{Name(name), Address(address), Phone(firstPhoneRaw)}, "|")
+	sum := sha256.Sum256([]byte(src))
+	return hex.EncodeToString(sum[:16])
+}
+
+// Kind — класс ссылки карточки (RECON §5).
+type Kind int
+
+const (
+	// KindOwn — свой сайт (хост не попал ни в один список).
+	KindOwn Kind = iota
+	// KindBooking — домен сервиса онлайн-записи.
+	KindBooking
+	// KindSocial — соцсеть или мессенджер.
+	KindSocial
+	// KindIgnore — агрегатор/справочник, «своим сайтом» не считается.
+	KindIgnore
+)
+
+// LinkKind классифицирует хост по RECON §5: точное совпадение с доменом ИЛИ
+// суффикс *.{домен}. Приоритет: booking → social → ignore → own.
+func LinkKind(host string, booking, socials, ignoreSite []string) Kind {
+	host = strings.ToLower(strings.TrimSpace(host))
+	switch {
+	case hostMatches(host, booking):
+		return KindBooking
+	case hostMatches(host, socials):
+		return KindSocial
+	case hostMatches(host, ignoreSite):
+		return KindIgnore
+	}
+	return KindOwn
+}
+
+// hostMatches проверяет точное совпадение хоста с доменом или его поддомен.
+func hostMatches(host string, domains []string) bool {
+	for _, d := range domains {
+		d = strings.ToLower(strings.TrimSpace(d))
+		if d == "" {
+			continue
+		}
+		if host == d || strings.HasSuffix(host, "."+d) {
+			return true
+		}
+	}
+	return false
+}
+
+// HostOf извлекает хост из URL по правилам v1 (дизассемблер hostOf):
+// TrimSpace, при отсутствии схемы подставляется http://, хост без порта,
+// нижний регистр, префикс www. отбрасывается. Некорректный URL → "".
+func HostOf(rawURL string) string {
+	s := strings.TrimSpace(rawURL)
+	if s == "" {
+		return ""
+	}
+	if !strings.Contains(s, "://") {
+		s = "http://" + s
+	}
+	u, err := url.Parse(s)
+	if err != nil {
+		return ""
+	}
+	host := strings.ToLower(u.Hostname())
+	return strings.TrimPrefix(host, "www.")
+}
+
+// earthRadiusM — средний радиус Земли в метрах.
+const earthRadiusM = 6371000.0
+
+// DistanceMeters считает расстояние между точками по формуле хаверсина.
+func DistanceMeters(lat1, lon1, lat2, lon2 float64) float64 {
+	const rad = math.Pi / 180
+	phi1, phi2 := lat1*rad, lat2*rad
+	dPhi := (lat2 - lat1) * rad
+	dLambda := (lon2 - lon1) * rad
+
+	sinPhi := math.Sin(dPhi / 2)
+	sinLambda := math.Sin(dLambda / 2)
+	a := sinPhi*sinPhi + math.Cos(phi1)*math.Cos(phi2)*sinLambda*sinLambda
+	return 2 * earthRadiusM * math.Asin(math.Sqrt(a))
+}
+
+// Clean очищает текст сайта (дизассемблер v1 Clean): NBSP, zero-width
+// U+200B..U+200D и BOM → пробел, затем TrimSpace и \s+ → " ".
+func Clean(s string) string {
+	s = strings.Map(cleanSpaceRune, s)
+	s = strings.TrimSpace(s)
+	return spaces.ReplaceAllString(s, " ")
+}
+
+// cleanSpaceRune заменяет невидимые пробельные спецсимволы на обычный пробел.
+func cleanSpaceRune(r rune) rune {
+	switch {
+	case r == '\u00a0', r >= '\u200b' && r <= '\u200d', r == '\ufeff':
+		return ' '
+	}
+	return r
+}
diff --git a/parser/v2/internal/normalize/normalize_test.go b/parser/v2/internal/normalize/normalize_test.go
new file mode 100644
index 0000000..4ab5d96
--- /dev/null
+++ b/parser/v2/internal/normalize/normalize_test.go
@@ -0,0 +1,325 @@
+package normalize
+
+import (
+	"math"
+	"slices"
+	"testing"
+)
+
+// TestName проверяет нормализацию имени по RECON §2: регистр, ё→е, кавычки,
+// посимвольная чистка, стоп-слова и схлопывание пробелов.
+func TestName(t *testing.T) {
+	cases := []struct{ in, want string }{
+		{"Шоколад", "шоколад"},
+		{"ООО Ёлка", "елка"},
+		{"  ООО «Ёлка»  ", "елка"},
+		{`Салон "Красоты"`, "салон красоты"},
+		{"ИП Иванов`", "иванов"},
+		{"ЁЛКА", "елка"},
+		{"Салон-2", "салон 2"},
+		{"hello_world", "hello world"},
+		{"ООО ОАО ЗАО ПАО АО ИП НКО ФГУП МУП ГУП", ""},
+		{"ООО Салон ОАО Красоты", "салон красоты"},
+		{"", ""},
+		{"   ", ""},
+	}
+	for _, c := range cases {
+		if got := Name(c.in); got != c.want {
+			t.Errorf("Name(%q) = %q, ожидалось %q", c.in, got, c.want)
+		}
+	}
+}
+
+// TestAddress проверяет нормализацию адреса по RECON §2: 24 пары-синонима
+// удаляются, «Казань» и «Улица» выпадают, офис остаётся.
+func TestAddress(t *testing.T) {
+	cases := []struct{ in, want string }{
+		{"Улица Адоратского, 27, Казань", "адоратского 27"},
+		{"ул. Адоратского, 27", "адоратского 27"},
+		{"ул. Салиха Батыева, 17, офис 1007", "салиха батыева 17 офис 1007"},
+		{"Республика Татарстан, г. Казань, ул. Баумана, д. 5, корп. 2, стр. 1, литер А", "баумана 5 2 1 а"},
+		{"пр. Победы, 10", "победы 10"},
+		{"Набережная реки Казанки, 1", "реки казанки 1"},
+		{"б-р Славы, 1", "славы 1"},
+		{"", ""},
+		{"   ", ""},
+	}
+	for _, c := range cases {
+		if got := Address(c.in); got != c.want {
+			t.Errorf("Address(%q) = %q, ожидалось %q", c.in, got, c.want)
+		}
+	}
+}
+
+// TestAddressPairsAll проверяет, что каждая из 24 пар RECON §2 действительно
+// удаляется: список в брифе должен совпадать с RECON дословно.
+func TestAddressPairsAll(t *testing.T) {
+	pairs := []string{
+		"республика татарстан", "казань", "г.", "ул.", "улица", "пр.", "проспект",
+		"пер.", "переулок", "б-р", "бульвар", "ш.", "шоссе", "наб.", "набережная",
+		"пл.", "площадь", "проезд", "тупик", "аллея", "д.", "корп.", "стр.", "литер",
+	}
+	for _, p := range pairs {
+		in := p + " Ленина, 5"
+		if got := Address(in); got != "ленина 5" {
+			t.Errorf("Address(%q) = %q, ожидалось %q (пара %q не удалена)", in, got, "ленина 5", p)
+		}
+	}
+}
+
+// TestPhone проверяет все ветки нормализации телефона (RECON §2).
+//
+// Вход «7903305239» из брифа — опечатка: ожидаемое там «79033052390» требует
+// лишнего нуля, которого нет во входе. Дизассемблер v1 подтверждает RECON:
+// 10 цифр → «7»+номер, т.е. «77903305239». 10-значный национальный номер
+// 9033052390 даёт ожидаемое «79033052390».
+func TestPhone(t *testing.T) {
+	cases := []struct{ in, want string }{
+		{"89033052390", "79033052390"},
+		{"779625627086", "79625627086"},
+		{"9033052390", "79033052390"},
+		{"7903305239", "77903305239"},
+		{"+7 (903) 305-23-90", "79033052390"},
+		{"8 903 305 23 90", "79033052390"},
+		{"abc", ""},
+		{"", ""},
+		{"812345678901", ""}, // 12 цифр, но не «77»
+		{"790330523901", ""}, // 12 цифр, но не «77»
+	}
+	for _, c := range cases {
+		if got := Phone(c.in); got != c.want {
+			t.Errorf("Phone(%q) = %q, ожидалось %q", c.in, got, c.want)
+		}
+	}
+}
+
+// TestPhones проверяет разбор списка телефонов: разделитель — запятая,
+// пустые и мусорные значения выбрасываются.
+func TestPhones(t *testing.T) {
+	cases := []struct {
+		in   string
+		want []string
+	}{
+		{"79297614777, 79033052390", []string{"79297614777", "79033052390"}},
+		{"89297614777,abc,,89033052390", []string{"79297614777", "79033052390"}},
+		{"abc", nil},
+		{"", nil},
+	}
+	for _, c := range cases {
+		got := Phones(c.in)
+		if len(got) != len(c.want) {
+			t.Errorf("Phones(%q) = %v, ожидалось %v", c.in, got, c.want)
+			continue
+		}
+		if !slices.Equal(got, c.want) {
+			t.Errorf("Phones(%q) = %v, ожидалось %v", c.in, got, c.want)
+		}
+	}
+}
+
+// TestUnique проверяет дедупликацию с сохранением порядка первого вхождения.
+func TestUnique(t *testing.T) {
+	got := Unique([]string{"a", "b", "a", "c", "b"})
+	want := []string{"a", "b", "c"}
+	if !slices.Equal(got, want) {
+		t.Errorf("Unique = %v, ожидалось %v", got, want)
+	}
+	if n := len(Unique(nil)); n != 0 {
+		t.Errorf("len(Unique(nil)) = %d, ожидалось 0", n)
+	}
+}
+
+// TestSimilarity проверяет нормированное расстояние Левенштейна (выбор v2).
+func TestSimilarity(t *testing.T) {
+	cases := []struct {
+		a, b string
+		want float64
+	}{
+		{"шоколад", "шоколад", 1},
+		{"", "", 1},
+		{"", "салон", 0},
+		{"салон", "салун", 0.8},
+		{"ёлка", "елка", 0.75},
+	}
+	for _, c := range cases {
+		if got := Similarity(c.a, c.b); math.Abs(got-c.want) > 1e-9 {
+			t.Errorf("Similarity(%q, %q) = %v, ожидалось %v", c.a, c.b, got, c.want)
+		}
+	}
+}
+
+// TestFingerprintV1 проверяет формулу v1 (RECON §2) на эталонах из БД.
+func TestFingerprintV1(t *testing.T) {
+	cases := []struct{ name, address, phone, want string }{
+		{"Шоколад", "ул. Салиха Батыева, 17, офис 1007", "79172349313", "07642b7cd6593a38a1a1652afbb1a0e0"},
+		{"Aitan Babayeva", "Улица Адоратского, 27, Казань", "79179259436", "bbffa0a86025abcf774df266278ce06f"},
+		{"Aitan Babayeva", "Улица Адоратского, 27, Казань", "79625627086", "56d9860a557fcfc4033118acb23decb5"},
+		{"Аймеди", "село Усады, Счастливая ул., 11", "79297614777", "0b0a903a87c6057684bff5bb6aca2fa5"},
+	}
+	for _, c := range cases {
+		if got := FingerprintV1(c.name, c.address, c.phone); got != c.want {
+			t.Errorf("FingerprintV1(%q, %q, %q) = %q, ожидалось %q", c.name, c.address, c.phone, got, c.want)
+		}
+	}
+}
+
+// TestFingerprintR4 проверяет канонизацию R4: телефон — лексикографический
+// минимум нормализованных телефонов, поэтому ни порядок, ни формат не влияют;
+// одиночный телефон даёт тот же ключ, что v1.
+func TestFingerprintR4(t *testing.T) {
+	const name, address = "Аймеди", "село Усады, Счастливая ул., 11"
+	phones := []string{"79297614777", "79033052390"}
+	got := Fingerprint(name, address, phones)
+	// R4-ключ вычислен по формуле, не из эталонной БД (min нормализованных
+	// телефонов = «79033052390»).
+	if got != "306ef52c224f5b0b059a5277f14ae10c" {
+		t.Errorf("Fingerprint(Аймеди) = %q, ожидалось %q", got, "306ef52c224f5b0b059a5277f14ae10c")
+	}
+	if rev := Fingerprint(name, address, []string{"79033052390", "79297614777"}); rev != got {
+		t.Errorf("порядок телефонов изменил результат: %q != %q", rev, got)
+	}
+	v1 := FingerprintV1(name, address, "79297614777")
+	if v1 != "0b0a903a87c6057684bff5bb6aca2fa5" {
+		t.Fatalf("v1-эталон Аймеди = %q, ожидалось %q", v1, "0b0a903a87c6057684bff5bb6aca2fa5")
+	}
+	if got == v1 {
+		t.Errorf("Fingerprint R4 совпал с v1-эталоном %q, ожидалось отличие", v1)
+	}
+
+	const chocolate = "Шоколад"
+	const chocolateAddress = "ул. Салиха Батыева, 17, офис 1007"
+	if one := Fingerprint(chocolate, chocolateAddress, []string{"79172349313"}); one != "07642b7cd6593a38a1a1652afbb1a0e0" {
+		t.Errorf("Fingerprint(Шоколад) = %q, ожидалось %q", one, "07642b7cd6593a38a1a1652afbb1a0e0")
+	}
+}
+
+// TestFingerprintR4MixedFormats проверяет, что Fingerprint нормализует телефоны
+// внутри (V2-SPEC §4): ключ инвариантен к формату и порядку, минимум берётся
+// по нормализованным значениям.
+func TestFingerprintR4MixedFormats(t *testing.T) {
+	const name, address = "Aitan Babayeva", "Улица Адоратского, 27, Казань"
+	mixed := Fingerprint(name, address, []string{"779625627086", "89033052390"})
+	normalized := Fingerprint(name, address, []string{"79033052390", "79625627086"})
+	if mixed != normalized {
+		t.Errorf("формат/порядок телефонов изменил результат: %q != %q", mixed, normalized)
+	}
+	// Минимальный нормализованный телефон — «79033052390».
+	if want := FingerprintV1(name, address, "79033052390"); mixed != want {
+		t.Errorf("Fingerprint = %q, ожидался ключ от min-телефона %q", mixed, want)
+	}
+}
+
+// TestFingerprintDegenerate проверяет вырожденный вход: все части пусты →
+// склейка «||», хэш считается по формуле без фолбэков (RECON §2).
+func TestFingerprintDegenerate(t *testing.T) {
+	// hex(sha256("||")[:16]) — вычислено по формуле, не из эталонной БД.
+	got := Fingerprint("ООО", "", []string{""})
+	if want := "565d240f5343e625ae579a4d45a770f1"; got != want {
+		t.Errorf("Fingerprint(пустые части) = %q, ожидалось %q", got, want)
+	}
+}
+
+// Списки доменов — дословно из RECON §5.
+var (
+	bookingDomains = []string{
+		"yclients.com", "yclients.ru", "dikidi.ru", "dikidi.net",
+		"navse360.ru", "beautypro.ru", "sberhealth.ru",
+	}
+	socialDomains = []string{
+		"vk.com", "vk.ru", "t.me", "telegram.me", "wa.me", "whatsapp.com",
+		"max.ru", "instagram.com", "facebook.com", "ok.ru", "youtube.com",
+		"youtu.be", "tiktok.com", "taplink.cc", "linktr.ee",
+	}
+	ignoreDomains = []string{
+		"yclients.com", "yclients.ru", "navse360.ru", "dikidi.ru", "dikidi.net",
+		"beautypro.ru", "vk.com", "vk.ru", "t.me", "telegram.me", "wa.me",
+		"whatsapp.com", "max.ru", "instagram.com", "facebook.com", "ok.ru",
+		"youtube.com", "youtu.be", "tiktok.com", "2gis.ru", "flamp.ru",
+		"yandex.ru", "ya.ru", "google.com", "goo.gl", "zoon.ru", "prodoctorov.ru",
+		"napopravku.ru", "docdoc.ru", "sberhealth.ru", "yell.ru", "otzovik.com",
+		"avito.ru", "youla.ru", "taplink.cc", "linktr.ee", "link.2gis.ru",
+		"rubri.co", "mydash.ru", "spr.ru", "orgpage.ru", "orgportal.ru",
+		"wikimapia.org", "wikipedia.org", "tripadvisor.ru", "tripadvisor.com",
+		"hh.ru", "rabota.ru", "dzen.ru", "mail.ru", "livejournal.com",
+		"pinterest.com", "tumblr.com", "viber.com", "telegram.org", "medportal.ru",
+		"kp.ru", "ria.ru", "rbc.ru", "whocalls.me", "spravportal.ru",
+		"zvonili.com", "kto-zvonil.com", "phonebook.ru", "telpoisk.ru", "nums.ru",
+	}
+)
+
+// TestLinkKind проверяет классификацию хоста по RECON §5: точное совпадение
+// или суффикс *.{домен}; приоритет booking → social → ignore → own.
+func TestLinkKind(t *testing.T) {
+	cases := []struct {
+		host string
+		want Kind
+	}{
+		{"yclients.com", KindBooking},
+		{"foo.yclients.com", KindBooking},
+		{"sberhealth.ru", KindBooking}, // есть и в booking, и в ignore — booking приоритетнее
+		{"vk.com", KindSocial},
+		{"VK.COM", KindSocial},
+		{"t.me", KindSocial},
+		{"2gis.ru", KindIgnore},
+		{"zoon.ru", KindIgnore},
+		{"my-salon-kzn.ru", KindOwn},
+		{"notyclients.com", KindOwn},
+		{"yclients.com.evil.ru", KindOwn},
+		{"", KindOwn},
+	}
+	for _, c := range cases {
+		if got := LinkKind(c.host, bookingDomains, socialDomains, ignoreDomains); got != c.want {
+			t.Errorf("LinkKind(%q) = %v, ожидалось %v", c.host, got, c.want)
+		}
+	}
+}
+
+// TestHostOf проверяет извлечение хоста из URL по правилам v1: подстановка
+// схемы, без пути/порта, нижний регистр, срез префикса www.
+func TestHostOf(t *testing.T) {
+	cases := []struct{ in, want string }{
+		{"https://foo.yclients.com/path?x=1#frag", "foo.yclients.com"},
+		{"https://VK.COM", "vk.com"},
+		{"http://example.com:8443/x", "example.com"},
+		{"https://yclients.com", "yclients.com"},
+		{"vk.com/path", "vk.com"},
+		{"https://www.yclients.com/x", "yclients.com"},
+		{"www.vk.com", "vk.com"},
+		{"", ""},
+		{"not a url", ""},
+	}
+	for _, c := range cases {
+		if got := HostOf(c.in); got != c.want {
+			t.Errorf("HostOf(%q) = %q, ожидалось %q", c.in, got, c.want)
+		}
+	}
+}
+
+// TestDistanceMeters проверяет хаверсин: нулевая дистанция для одной точки и
+// ~40 м при разнице широты 0.00036°.
+func TestDistanceMeters(t *testing.T) {
+	if d := DistanceMeters(55.75, 49.10, 55.75, 49.10); d != 0 {
+		t.Errorf("DistanceMeters(та же точка) = %v, ожидалось 0", d)
+	}
+	d := DistanceMeters(55.75, 49.10, 55.75036, 49.10)
+	if math.Abs(d-40) > 1 {
+		t.Errorf("DistanceMeters(+0.00036°) = %v, ожидалось ~40 м", d)
+	}
+}
+
+// TestClean проверяет очистку текста сайтов (дизассемблер v1 Clean):
+// NBSP/zero-width/BOM → пробел, TrimSpace, \s+ → " ".
+func TestClean(t *testing.T) {
+	cases := []struct{ in, want string }{
+		{"  a\tb\nc  ", "a b c"},
+		{"a\u00a0b", "a b"},
+		{"a\u200bb", "a b"},
+		{"\ufeff x \ufeff", "x"},
+		{"", ""},
+	}
+	for _, c := range cases {
+		if got := Clean(c.in); got != c.want {
+			t.Errorf("Clean(%q) = %q, ожидалось %q", c.in, got, c.want)
+		}
+	}
+}
diff --git a/parser/v2/internal/score/score.go b/parser/v2/internal/score/score.go
new file mode 100644
index 0000000..1321270
--- /dev/null
+++ b/parser/v2/internal/score/score.go
@@ -0,0 +1,115 @@
+// Package score — чтение score.yaml: веса признаков, множитель no_own_site,
+// scale, пороги work/queue и значения ниш (V2-SPEC §6, R2).
+//
+// Ничего не хардкодится: все значения берутся из файла, признак, которого нет
+// в features, получает вес 0 (Spec.Weight). Load возвращает предупреждения
+// о неполных секциях — их выводит вызывающий код один раз при старте,
+// включая предупреждение о пустой niches (один раз, не на каждый лид).
+package score
+
+import (
+	"fmt"
+	"os"
+
+	"gopkg.in/yaml.v3"
+)
+
+// Spec — разобранный score.yaml. Features — вес по имени признака;Niches —
+// ниша → 0..1 по среднему чеку; NichesEmpty фиксирует пустую секцию niches.
+type Spec struct {
+	Features    map[string]float64 // вес по имени признака
+	Multiplier  float64            // multiplier.no_own_site
+	Scale       float64
+	Work, Queue float64 // thresholds: итог ≥Work — в работу, ≥Queue — очередь
+	Niches      map[string]float64
+	NichesEmpty bool
+}
+
+// featureYAML — элемент features: имя признака → {weight}.
+type featureYAML struct {
+	Weight *float64 `yaml:"weight"`
+}
+
+// rawSpec — YAML-схема score.yaml; указатели отличают отсутствующий ключ
+// от нулевого значения.
+type rawSpec struct {
+	Features   map[string]featureYAML `yaml:"features"`
+	Multiplier struct {
+		NoOwnSite *float64 `yaml:"no_own_site"`
+	} `yaml:"multiplier"`
+	Scale      *float64 `yaml:"scale"`
+	Thresholds struct {
+		Work  *float64 `yaml:"work"`
+		Queue *float64 `yaml:"queue"`
+	} `yaml:"thresholds"`
+	Niches map[string]float64 `yaml:"niches"`
+}
+
+// Load читает score.yaml по пути path и возвращает спецификацию и список
+// предупреждений о неполных секциях (§6: thresholds, features, niches).
+// Отсутствующий multiplier.no_own_site или scale — ошибка: подставлять
+// значения из кода запрещено (§6), конфиг неполон.
+func Load(path string) (*Spec, []string, error) {
+	data, err := os.ReadFile(path)
+	if err != nil {
+		return nil, nil, fmt.Errorf("score: чтение %s: %w", path, err)
+	}
+	raw := rawSpec{}
+	if err := yaml.Unmarshal(data, &raw); err != nil {
+		return nil, nil, fmt.Errorf("score: разбор %s: %w", path, err)
+	}
+
+	spec := &Spec{
+		Features:    make(map[string]float64, len(raw.Features)),
+		Niches:      make(map[string]float64, len(raw.Niches)),
+		NichesEmpty: len(raw.Niches) == 0,
+	}
+	for name, f := range raw.Features {
+		if f.Weight != nil {
+			spec.Features[name] = *f.Weight
+		}
+	}
+	// §6 (R2): ничего не подставляется из кода — multiplier/scale обязаны
+	// быть в score.yaml, иначе конфиг неполон и запуск невозможен (fail-fast).
+	if raw.Multiplier.NoOwnSite == nil {
+		return nil, nil, fmt.Errorf("score: %s: отсутствует multiplier.no_own_site", path)
+	}
+	spec.Multiplier = *raw.Multiplier.NoOwnSite
+	if raw.Scale == nil {
+		return nil, nil, fmt.Errorf("score: %s: отсутствует scale", path)
+	}
+	spec.Scale = *raw.Scale
+	if raw.Thresholds.Work != nil {
+		spec.Work = *raw.Thresholds.Work
+	}
+	if raw.Thresholds.Queue != nil {
+		spec.Queue = *raw.Thresholds.Queue
+	}
+	for niche, v := range raw.Niches {
+		spec.Niches[niche] = v
+	}
+	return spec, raw.warnings(), nil
+}
+
+// Weight возвращает вес признака по имени; признака нет в features → 0,
+// без ошибки (§6).
+func (s *Spec) Weight(name string) float64 {
+	return s.Features[name]
+}
+
+// warnings перечисляет неполные секции score.yaml (§6: предупреждение
+// при старте; niches — одно предупреждение, не на каждый лид). Отсутствие
+// multiplier/scale здесь не перечислено: это ошибка Load, не предупреждение.
+func (r *rawSpec) warnings() []string {
+	var w []string
+	if r.Thresholds.Work == nil || r.Thresholds.Queue == nil {
+		w = append(w, "thresholds: не заданы work/queue — пороги считают 0")
+	}
+	if len(r.Features) == 0 {
+		w = append(w, "features: секция отсутствует или пуста — все веса 0")
+	}
+	if len(r.Niches) == 0 {
+		w = append(w, "niches: секция пуста — признак niche всегда 0")
+	}
+	return w
+}
diff --git a/parser/v2/internal/score/score_test.go b/parser/v2/internal/score/score_test.go
new file mode 100644
index 0000000..909c48d
--- /dev/null
+++ b/parser/v2/internal/score/score_test.go
@@ -0,0 +1,180 @@
+package score
+
+import (
+	"os"
+	"path/filepath"
+	"strings"
+	"testing"
+)
+
+// TestLoadRealScoreYAML проверяет загрузку реального score.yaml из корня
+// репозитория: веса по имени признака, множитель, scale, пороги и пустая
+// секция niches (V2-SPEC §6).
+func TestLoadRealScoreYAML(t *testing.T) {
+	path := filepath.Join("..", "..", "..", "..", "score.yaml")
+	spec, warnings, err := Load(path)
+	if err != nil {
+		t.Fatalf("Load(%q): %v", path, err)
+	}
+
+	if got := spec.Weight("reviews"); got != 0.25 {
+		t.Errorf("Weight(reviews) = %v, ожидалось 0.25", got)
+	}
+	if got := spec.Weight("rating"); got != 0.15 {
+		t.Errorf("Weight(rating) = %v, ожидалось 0.15", got)
+	}
+	if got := spec.Weight("bogus"); got != 0 {
+		t.Errorf("Weight(bogus) = %v, ожидалось 0 без ошибки", got)
+	}
+	if spec.Multiplier != 1.15 {
+		t.Errorf("Multiplier = %v, ожидалось 1.15", spec.Multiplier)
+	}
+	if spec.Scale != 100 {
+		t.Errorf("Scale = %v, ожидалось 100", spec.Scale)
+	}
+	if spec.Work != 60 || spec.Queue != 45 {
+		t.Errorf("Work/Queue = %v/%v, ожидалось 60/45", spec.Work, spec.Queue)
+	}
+	if !spec.NichesEmpty {
+		t.Error("NichesEmpty = false, ожидалось true (секция niches в файле пуста)")
+	}
+	if len(spec.Niches) != 0 {
+		t.Errorf("Niches = %v, ожидалось пусто", spec.Niches)
+	}
+
+	// Неполных секций в реальном файле нет, niches пуста — одно предупреждение.
+	joined := strings.Join(warnings, "\n")
+	if !strings.Contains(joined, "niches") {
+		t.Errorf("в warnings нет предупреждения о пустой niches: %q", joined)
+	}
+	for _, forbidden := range []string{"thresholds", "features", "multiplier", "scale"} {
+		if strings.Contains(joined, forbidden) {
+			t.Errorf("warnings содержит %q при полном score.yaml: %q", forbidden, joined)
+		}
+	}
+}
+
+// TestLoadMissingFeature проверяет, что отсутствие признака в features даёт
+// вес 0 без ошибки (§6): признаки считаются по имени, ничего не хардкодится.
+func TestLoadMissingFeature(t *testing.T) {
+	body := `
+features:
+  reviews:
+    weight: 0.25
+multiplier:
+  no_own_site: 1.15
+scale: 100
+thresholds:
+  work: 60
+  queue: 45
+`
+	spec, _, err := Load(writeTemp(t, body))
+	if err != nil {
+		t.Fatalf("Load: %v", err)
+	}
+	if got := spec.Weight("freshness"); got != 0 {
+		t.Errorf("Weight(freshness) = %v, ожидалось 0 (признака нет в features)", got)
+	}
+	if got := spec.Weight("reviews"); got != 0.25 {
+		t.Errorf("Weight(reviews) = %v, ожидалось 0.25", got)
+	}
+}
+
+// TestLoadNiches проверяет заполненную секцию niches: значения читаются,
+// NichesEmpty сбрасывается.
+func TestLoadNiches(t *testing.T) {
+	body := `
+features:
+  reviews:
+    weight: 0.25
+multiplier:
+  no_own_site: 1.15
+scale: 100
+thresholds:
+  work: 60
+  queue: 45
+niches:
+  barbershop: 0.6
+`
+	spec, warnings, err := Load(writeTemp(t, body))
+	if err != nil {
+		t.Fatalf("Load: %v", err)
+	}
+	if got := spec.Niches["barbershop"]; got != 0.6 {
+		t.Errorf("Niches[barbershop] = %v, ожидалось 0.6", got)
+	}
+	if spec.NichesEmpty {
+		t.Error("NichesEmpty = true, ожидалось false при заполненной niches")
+	}
+	if len(warnings) != 0 {
+		t.Errorf("warnings = %v, ожидалось пусто (конфиг полный)", warnings)
+	}
+}
+
+// TestLoadIncomplete проверяет предупреждения при неполных thresholds и
+// features (§6: предупреждение при старте).
+func TestLoadIncomplete(t *testing.T) {
+	body := `
+features:
+  reviews:
+    weight: 0.25
+multiplier:
+  no_own_site: 1.15
+scale: 100
+`
+	spec, warnings, err := Load(writeTemp(t, body))
+	if err != nil {
+		t.Fatalf("Load: %v", err)
+	}
+	joined := strings.Join(warnings, "\n")
+	if !strings.Contains(joined, "thresholds") {
+		t.Errorf("в warnings нет предупреждения о thresholds: %q", joined)
+	}
+	if spec.Work != 0 || spec.Queue != 0 {
+		t.Errorf("Work/Queue = %v/%v, ожидалось 0/0 (в файле нет)", spec.Work, spec.Queue)
+	}
+}
+
+// TestLoadMissingMultiplierScale проверяет fail-fast (§6, ревью I1): отсутствие
+// multiplier.no_own_site или scale в score.yaml — ошибка Load, подстановок
+// из кода нет.
+func TestLoadMissingMultiplierScale(t *testing.T) {
+	base := `
+features:
+  reviews:
+    weight: 0.25
+thresholds:
+  work: 60
+  queue: 45
+`
+	if _, _, err := Load(writeTemp(t, base+"scale: 100\n")); err == nil {
+		t.Error("Load без multiplier вернул nil-error, ожидалась ошибка")
+	}
+	if _, _, err := Load(writeTemp(t, base+"multiplier:\n  no_own_site: 1.15\n")); err == nil {
+		t.Error("Load без scale вернул nil-error, ожидалась ошибка")
+	}
+}
+
+// TestLoadErrors проверяет ошибки чтения и разбора score.yaml.
+func TestLoadErrors(t *testing.T) {
+	if _, _, err := Load(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
+		t.Error("Load несуществующего файла вернул nil-error")
+	}
+	bad := filepath.Join(t.TempDir(), "bad.yaml")
+	if err := os.WriteFile(bad, []byte("features: [не закрыт"), 0o600); err != nil {
+		t.Fatal(err)
+	}
+	if _, _, err := Load(bad); err == nil {
+		t.Error("Load битого YAML вернул nil-error")
+	}
+}
+
+// writeTemp пишет yaml в временный каталог теста.
+func writeTemp(t *testing.T, body string) string {
+	t.Helper()
+	path := filepath.Join(t.TempDir(), "score.yaml")
+	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
+		t.Fatal(err)
+	}
+	return path
+}
diff --git a/parser/v2/internal/solvency/solvency.go b/parser/v2/internal/solvency/solvency.go
new file mode 100644
index 0000000..1581b42
--- /dev/null
+++ b/parser/v2/internal/solvency/solvency.go
@@ -0,0 +1,210 @@
+// Package solvency — единственная точка расчёта платёжеспособности лида
+// по V2-SPEC §6 (R2): формула строго по score.yaml, без нормализации на
+// известные веса и без клэмпа; признак без данных = 0 с объяснением в why;
+// тир по порогам work/queue (R2), множитель no_own_site (R9), соцсети по
+// R12, максимум для why по R13. Все числа — из score.yaml, не из кода.
+package solvency
+
+import (
+	"fmt"
+	"math"
+	"sort"
+	"strings"
+	"time"
+
+	"evanora/parser/v2/internal/score"
+)
+
+// Input — факты по лиду, нужные для расчёта solvency (§6).
+type Input struct {
+	Reviews      int
+	Rating       float64
+	LastReviewAt *time.Time // nil — даты последнего отзыва нет
+	Niche        string
+	BranchCount  *int // nil — числа точек нет
+	// HasPhone/HasMessenger — каналы связи (признак reachability).
+	HasPhone, HasMessenger bool
+	// SocialsTotal — найдено ссылок; SocialsChecked — проверено HTTP
+	// (живые + мёртвые, R12/П5); SocialsLive — из них живых (2xx/3xx).
+	SocialsTotal, SocialsLive, SocialsChecked int
+	// SiteYandex/Site2gis — «свой сайт» (R9: строго оба false → множитель).
+	SiteYandex, Site2gis bool
+}
+
+// Result — значение, тир, текстовое разложение и максимум по score.yaml.
+type Result struct {
+	Value float64
+	Tier  string // "A", "B" или "C"
+	Why   string // части через « · », русский текст
+	Max   float64
+}
+
+// Compute считает solvency по одному лиду (§6):
+// Σ(признак × вес) × множитель no_own_site × scale, без клэмпа.
+func Compute(in Input, sp *score.Spec, now time.Time) Result {
+	var sum float64
+	parts := make([]string, 0, 9)
+
+	// add — признак со значением: и в сумму, и в why.
+	add := func(label string, value, weight float64, note string) {
+		sum += value * weight
+		parts = append(parts, fmt.Sprintf("%s %.2f×%.2f (%s)", label, value, weight, note))
+	}
+	// miss — признак без данных: 0 (веса нет) и объяснение в why.
+	miss := func(label, reason string) {
+		parts = append(parts, fmt.Sprintf("%s — %s (0)", label, reason))
+	}
+
+	// reviews: log10(n)/2.5, потолок 1.0; n=0 → 0.
+	rv := 0.0
+	if in.Reviews > 0 {
+		rv = math.Min(1.0, math.Log10(float64(in.Reviews))/2.5)
+	}
+	add("отзывы", rv, sp.Weight("reviews"), fmt.Sprintf("отзывов %d", in.Reviews))
+
+	// rating: (r − 3.5)/1.5 без клэмпа (§6; min_rating=4.0 гарантирует >0).
+	ra := (in.Rating - 3.5) / 1.5
+	add("рейтинг", ra, sp.Weight("rating"), fmt.Sprintf("рейтинг %.1f", in.Rating))
+
+	// freshness: ≤30 дн = 1.0; ≤90 = 0.6; ≤180 = 0.3; иначе 0; nil → 0.
+	if in.LastReviewAt == nil {
+		miss("свежесть", "нет данных о дате последнего отзыва")
+	} else {
+		hours := now.Sub(*in.LastReviewAt).Hours()
+		var fv float64
+		var note string
+		switch {
+		case hours <= 24*30:
+			fv, note = 1.0, "последний отзыв не старше 30 дней"
+		case hours <= 24*90:
+			fv, note = 0.6, "последний отзыв не старше 90 дней"
+		case hours <= 24*180:
+			fv, note = 0.3, "последний отзыв не старше 180 дней"
+		default:
+			fv, note = 0.0, fmt.Sprintf("последний отзыв %d дней назад", int(hours/24))
+		}
+		add("свежесть", fv, sp.Weight("freshness"), note)
+	}
+
+	// niche: значение из секции niches score.yaml; нет значения → 0.
+	if v, ok := sp.Niches[in.Niche]; ok {
+		add("ниша", v, sp.Weight("niche"), fmt.Sprintf("«%s» из score.yaml", in.Niche))
+	} else {
+		parts = append(parts, fmt.Sprintf("ниша «%s» отсутствует в score.yaml — 0", in.Niche))
+	}
+
+	// size: 1 точка = 0.3; 2–3 = 0.6; ≥4 = 1.0; nil → 0.
+	if in.BranchCount == nil {
+		miss("точки", "нет данных о числе точек")
+	} else {
+		n := *in.BranchCount
+		var sv float64
+		switch {
+		case n >= 4:
+			sv = 1.0
+		case n >= 2:
+			sv = 0.6
+		case n >= 1:
+			sv = 0.3
+		}
+		add("точки", sv, sp.Weight("size"), fmt.Sprintf("%d %s", n, pointsWord(n)))
+	}
+
+	// reachability: телефон+мессенджер = 1.0; только один из них = 0.6; нет = 0.
+	var rc float64
+	var rnote string
+	switch {
+	case in.HasPhone && in.HasMessenger:
+		rc, rnote = 1.0, "телефон и мессенджер"
+	case in.HasPhone:
+		rc, rnote = 0.6, "только телефон"
+	case in.HasMessenger:
+		rc, rnote = 0.6, "только мессенджер"
+	default:
+		rc, rnote = 0.0, "нет телефона и мессенджера"
+	}
+	add("доступность", rc, sp.Weight("reachability"), rnote)
+
+	// socials (R12): есть ≥1 живая → 1.0; все проверенные мёртвые → 0.4;
+	// ссылок нет → 0; проверены не все → 0 + предупреждение в why.
+	switch {
+	case in.SocialsTotal == 0:
+		parts = append(parts, "соцсети — нет ссылок (0)")
+	case in.SocialsLive >= 1:
+		add("соцсети", 1.0, sp.Weight("socials"), "живые")
+	case in.SocialsTotal > in.SocialsChecked:
+		// Есть непроверенные (403/429/таймаут/verify выключен) — вывода нет,
+		// молча считать нельзя: 0 и предупреждение (R12).
+		dead := in.SocialsChecked - in.SocialsLive // здесь live=0
+		parts = append(parts, fmt.Sprintf(
+			"соцсети — проверены не все (живых %d, мёртвых %d, непроверенных %d из %d) (0)",
+			in.SocialsLive, dead, in.SocialsTotal-in.SocialsChecked, in.SocialsTotal))
+	default: // checked > 0, живых нет — все проверенные мёртвые (404/410/NXDOMAIN)
+		add("соцсети", 0.4, sp.Weight("socials"), "живых нет, все проверенные мертвы")
+	}
+
+	// Множитель no_own_site (R9): строго site_yandex=0 && site_2gis=0;
+	// site_checks в условие не входит.
+	mult := 1.0
+	if !in.SiteYandex && !in.Site2gis {
+		mult = sp.Multiplier
+		parts = append(parts, fmt.Sprintf("нет своего сайта ×%.2f", mult))
+	}
+
+	value := sum * mult * sp.Scale
+
+	// Max (R13): scale × множитель × Σвесов — из файла, не хардкод.
+	maxValue := sp.Scale * mult * totalWeight(sp)
+
+	parts = append(parts, fmt.Sprintf("solvency %.1f/%.0f", value, maxValue))
+	return Result{
+		Value: value,
+		Tier:  tier(value, in.HasPhone, sp),
+		Why:   strings.Join(parts, " · "),
+		Max:   maxValue,
+	}
+}
+
+// tier — тир по R2: A ≥ work; B в [queue, work); C ниже queue; лид без
+// телефона — всегда C. Пороги берутся из score.yaml (sp.Work/sp.Queue).
+func tier(value float64, hasPhone bool, sp *score.Spec) string {
+	if !hasPhone {
+		return "C"
+	}
+	switch {
+	case value >= sp.Work:
+		return "A"
+	case value >= sp.Queue:
+		return "B"
+	default:
+		return "C"
+	}
+}
+
+// totalWeight — сумма весов всех признаков score.yaml; имена сортируются,
+// чтобы сумма не зависела от порядка ключей карты.
+func totalWeight(sp *score.Spec) float64 {
+	names := make([]string, 0, len(sp.Features))
+	for name := range sp.Features {
+		names = append(names, name)
+	}
+	sort.Strings(names)
+	var total float64
+	for _, name := range names {
+		total += sp.Features[name]
+	}
+	return total
+}
+
+// pointsWord — русское склонение числа точек: 1 точка, 2 точки, 5 точек.
+func pointsWord(n int) string {
+	mod10, mod100 := n%10, n%100
+	switch {
+	case mod10 == 1 && mod100 != 11:
+		return "точка"
+	case mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14):
+		return "точки"
+	default:
+		return "точек"
+	}
+}
diff --git a/parser/v2/internal/solvency/solvency_test.go b/parser/v2/internal/solvency/solvency_test.go
new file mode 100644
index 0000000..6737875
--- /dev/null
+++ b/parser/v2/internal/solvency/solvency_test.go
@@ -0,0 +1,378 @@
+package solvency
+
+import (
+	"math"
+	"os"
+	"path/filepath"
+	"strings"
+	"testing"
+	"time"
+
+	"evanora/parser/v2/internal/score"
+)
+
+// fixtureTime — фиксированное «сейчас» для тестов (UTC, без DST-сдвигов).
+var fixtureTime = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
+
+// loadReal читает реальный score.yaml из корня репозитория: fixture-тесты
+// обязаны совпадать с текущими весами файла, а не с константами теста.
+func loadReal(t *testing.T) *score.Spec {
+	t.Helper()
+	path := filepath.Join("..", "..", "..", "..", "score.yaml")
+	sp, _, err := score.Load(path)
+	if err != nil {
+		t.Fatalf("score.Load(%q): %v", path, err)
+	}
+	return sp
+}
+
+// loadSpec пишет yaml во временный каталог теста и загружает его.
+func loadSpec(t *testing.T, body string) *score.Spec {
+	t.Helper()
+	path := filepath.Join(t.TempDir(), "score.yaml")
+	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
+		t.Fatal(err)
+	}
+	sp, _, err := score.Load(path)
+	if err != nil {
+		t.Fatalf("score.Load(%q): %v", path, err)
+	}
+	return sp
+}
+
+func intPtr(n int) *int { return &n }
+func dayAgo(from time.Time, days int) *time.Time {
+	t := from.AddDate(0, 0, -days)
+	return &t
+}
+
+// близко — сравнение float с допуском.
+func близко(t *testing.T, what string, got, want, tol float64) {
+	t.Helper()
+	if math.Abs(got-want) > tol {
+		t.Errorf("%s = %v, ожидалось %v (±%v)", what, got, want, tol)
+	}
+}
+
+// TestComputeFixture — главный fixture из брифа на реальном score.yaml:
+// Reviews=59, Rating=4.9, свежесть nil, точек 2, телефон, соцсети живые,
+// своего сайта нет → 61.8/115, тир A; почему содержит финал и объяснения.
+func TestComputeFixture(t *testing.T) {
+	sp := loadReal(t)
+	in := Input{
+		Reviews:      59,
+		Rating:       4.9,
+		LastReviewAt: nil,
+		Niche:        "",
+		BranchCount:  intPtr(2),
+		HasPhone:     true,
+		HasMessenger: false,
+		SocialsTotal: 2, SocialsLive: 1, SocialsChecked: 2,
+		SiteYandex: false, Site2gis: false,
+	}
+	res := Compute(in, sp, fixtureTime)
+
+	близко(t, "Value", res.Value, 61.8, 0.05)
+	близко(t, "Max", res.Max, 115, 1e-9)
+	if res.Tier != "A" {
+		t.Errorf("Tier = %q, ожидалось A", res.Tier)
+	}
+
+	for _, want := range []string{
+		"solvency 61.8/115",
+		"нет своего сайта ×1.15",
+		"свежесть — нет данных о дате последнего отзыва (0)",
+		"ниша «» отсутствует в score.yaml — 0",
+		"точки 0.60×0.10 (2 точки)",
+		"доступность 0.60×0.10 (только телефон)",
+		"соцсети 1.00×0.10 (живые)",
+	} {
+		if !strings.Contains(res.Why, want) {
+			t.Errorf("Why не содержит %q:\n%s", want, res.Why)
+		}
+	}
+
+	// Порядок частей: отзывы · рейтинг · свежесть · ниша · точки ·
+	// доступность · соцсети · множитель · финал.
+	order := []string{"отзывы", "рейтинг", "свежесть", "ниша", "точки",
+		"доступность", "соцсети", "нет своего сайта", "solvency"}
+	prev := -1
+	for _, w := range order {
+		i := strings.Index(res.Why, w)
+		if i < 0 {
+			t.Fatalf("Why не содержит %q:\n%s", w, res.Why)
+		}
+		if i < prev {
+			t.Errorf("часть %q стоит раньше предыдущей:\n%s", w, res.Why)
+		}
+		prev = i
+	}
+
+	// Тот же ввод без телефона — всегда C (R2).
+	in.HasPhone = false
+	if res := Compute(in, sp, fixtureTime); res.Tier != "C" {
+		t.Errorf("Tier без телефона = %q, ожидалось C", res.Tier)
+	}
+}
+
+// TestTierBoundaries — границы тира R2 на порогах work=60, queue=45:
+// A ≥ work (включительно), B в [queue, work), C ниже queue; без телефона — C.
+func TestTierBoundaries(t *testing.T) {
+	sp := loadSpec(t, `
+features:
+  reviews:
+    weight: 0.25
+multiplier:
+  no_own_site: 1.15
+scale: 100
+thresholds:
+  work: 60
+  queue: 45
+`)
+	cases := []struct {
+		name  string
+		value float64
+		phone bool
+		want  string
+	}{
+		{"ровно work — A", 60.0, true, "A"},
+		{"чуть ниже work — B", 59.9, true, "B"},
+		{"ровно queue — B", 45.0, true, "B"},
+		{"чуть ниже queue — C", 44.9, true, "C"},
+		{"выше work без телефона — C", 100.0, false, "C"},
+		{"ниже queue без телефона — C", 10.0, false, "C"},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			if got := tier(c.value, c.phone, sp); got != c.want {
+				t.Errorf("tier(%v, %v) = %q, ожидалось %q", c.value, c.phone, got, c.want)
+			}
+		})
+	}
+}
+
+// TestComputeTiersE2E — тиры через полный Compute на реальном score.yaml.
+func TestComputeTiersE2E(t *testing.T) {
+	sp := loadReal(t)
+
+	// Сумма 0.50 (рейтинг 5.0 + свежесть 1.0 + 4 точки + тел/месс) ×1×100 = 50 → B.
+	in := Input{
+		Rating:       5.0,
+		LastReviewAt: dayAgo(fixtureTime, 10),
+		BranchCount:  intPtr(4),
+		HasPhone:     true, HasMessenger: true,
+		SiteYandex: true,
+	}
+	res := Compute(in, sp, fixtureTime)
+	близко(t, "Value (B)", res.Value, 50.0, 0.05)
+	if res.Tier != "B" {
+		t.Errorf("Tier = %q, ожидалось B (value %v)", res.Tier, res.Value)
+	}
+
+	// Плюс отзывы 59 и живая соцсеть → заметно выше work → A.
+	in.Reviews = 59
+	in.SocialsTotal, in.SocialsLive, in.SocialsChecked = 1, 1, 1
+	res = Compute(in, sp, fixtureTime)
+	близко(t, "Value (A)", res.Value, 77.7, 0.5)
+	if res.Tier != "A" {
+		t.Errorf("Tier = %q, ожидалось A (value %v)", res.Tier, res.Value)
+	}
+
+	// Всё пусто → 0 → C; рейтинг ниже 3.5 не клэмплся — значение уходит в минус.
+	res = Compute(Input{Rating: 3.5, SiteYandex: true}, sp, fixtureTime)
+	if res.Tier != "C" {
+		t.Errorf("Tier пустого лида = %q, ожидалось C", res.Tier)
+	}
+	res = Compute(Input{Rating: 2.0, SiteYandex: true}, sp, fixtureTime)
+	if res.Value >= 0 {
+		t.Errorf("Value при рейтинге 2.0 = %v, ожидалось отрицательное (без клэмпа)", res.Value)
+	}
+	if res.Tier != "C" {
+		t.Errorf("Tier при отрицательном значении = %q, ожидалось C", res.Tier)
+	}
+}
+
+// TestFreshness — свежесть: ≤30 дн = 1.0; ≤90 = 0.6; ≤180 = 0.3; иначе 0;
+// nil → 0 с объяснением. Вклад = значение × вес 0.15 × scale 100 (свой сайт).
+func TestFreshness(t *testing.T) {
+	sp := loadReal(t)
+	cases := []struct {
+		name   string
+		days   int
+		noDate bool
+		want   float64
+	}{
+		{"нет даты", 0, true, 0},
+		{"10 дней", 10, false, 15.0},
+		{"ровно 30 дней", 30, false, 15.0},
+		{"31 день", 31, false, 9.0},
+		{"ровно 90 дней", 90, false, 9.0},
+		{"91 день", 91, false, 4.5},
+		{"ровно 180 дней", 180, false, 4.5},
+		{"181 день", 181, false, 0},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			in := Input{Rating: 3.5, SiteYandex: true}
+			if !c.noDate {
+				in.LastReviewAt = dayAgo(fixtureTime, c.days)
+			}
+			res := Compute(in, sp, fixtureTime)
+			близко(t, "Value", res.Value, c.want, 1e-9)
+			if c.noDate && !strings.Contains(res.Why, "свежесть — нет данных о дате последнего отзыва (0)") {
+				t.Errorf("Why не объясняет отсутствие даты:\n%s", res.Why)
+			}
+		})
+	}
+}
+
+// TestSocials — соцсети по R12: ≥1 живая → 1.0; все проверенные мёртвые → 0.4;
+// ссылок нет → 0; проверены не все → 0 + предупреждение. Вклад = ×0.10×100.
+func TestSocials(t *testing.T) {
+	sp := loadReal(t)
+	cases := []struct {
+		name                 string
+		total, live, checked int
+		want                 float64
+		whyContains          string
+	}{
+		{"нет ссылок", 0, 0, 0, 0, "соцсети — нет ссылок (0)"},
+		{"есть живая", 2, 1, 2, 10.0, "(живые)"},
+		{"все проверенные мертвы", 3, 0, 3, 4.0, "все проверенные мертвы"},
+		{"проверены не все", 3, 0, 2, 0, "проверены не все"},
+		{"ничего не проверено", 3, 0, 0, 0, "проверены не все"},
+		{"живая есть — непроверенные не мешают", 5, 1, 4, 10.0, "(живые)"},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			in := Input{
+				Rating: 3.5, SiteYandex: true,
+				SocialsTotal: c.total, SocialsLive: c.live, SocialsChecked: c.checked,
+			}
+			res := Compute(in, sp, fixtureTime)
+			близко(t, "Value", res.Value, c.want, 1e-9)
+			if !strings.Contains(res.Why, c.whyContains) {
+				t.Errorf("Why не содержит %q:\n%s", c.whyContains, res.Why)
+			}
+		})
+	}
+
+	// Текст предупреждения с числами: живых 0, мёртвых 2, непроверенных 1 из 3.
+	in := Input{Rating: 3.5, SiteYandex: true, SocialsTotal: 3, SocialsChecked: 2}
+	res := Compute(in, sp, fixtureTime)
+	if !strings.Contains(res.Why, "живых 0, мёртвых 2, непроверенных 1 из 3") {
+		t.Errorf("Why без предупреждения с числами:\n%s", res.Why)
+	}
+}
+
+// TestReviewsCap — отзывы: log10(n)/2.5 с потолком 1.0; n=0 → 0.
+func TestReviewsCap(t *testing.T) {
+	sp := loadReal(t)
+
+	// 1000 отзывов: log10=3 → 1.2 → потолок 1.0; вклад 1.0×0.25×1.15×100 = 28.75.
+	res := Compute(Input{Reviews: 1000, Rating: 3.5}, sp, fixtureTime)
+	близко(t, "Value (потолок)", res.Value, 28.75, 1e-9)
+	if !strings.Contains(res.Why, "отзывы 1.00×0.25 (отзывов 1000)") {
+		t.Errorf("Why не показывает потолок:\n%s", res.Why)
+	}
+
+	// Ноль отзывов → 0.
+	res = Compute(Input{Rating: 3.5}, sp, fixtureTime)
+	близко(t, "Value (0 отзывов)", res.Value, 0, 1e-9)
+}
+
+// TestNicheFromSpec — ниша есть в score.yaml: её значение × вес.
+func TestNicheFromSpec(t *testing.T) {
+	sp := loadSpec(t, `
+features:
+  niche:
+    weight: 0.15
+multiplier:
+  no_own_site: 1.15
+scale: 100
+thresholds:
+  work: 60
+  queue: 45
+niches:
+  barbershop: 0.6
+`)
+	res := Compute(Input{Rating: 3.5, Niche: "barbershop", SiteYandex: true}, sp, fixtureTime)
+	близко(t, "Value", res.Value, 9.0, 1e-9) // 0.6 × 0.15 × 100
+	if !strings.Contains(res.Why, "«barbershop» из score.yaml") {
+		t.Errorf("Why не называет нишу:\n%s", res.Why)
+	}
+}
+
+// TestMultiplierAndMax — R9/R13: множитель только при site_yandex=0 && site_2gis=0;
+// Max = scale × множитель × Σвесов из файла (115 без сайта, 100 с сайтом).
+func TestMultiplierAndMax(t *testing.T) {
+	sp := loadReal(t)
+
+	// Нет своего сайта: ×1.15, Max = 115.
+	res := Compute(Input{Rating: 3.5}, sp, fixtureTime)
+	близко(t, "Max без сайта", res.Max, 115, 1e-9)
+	if !strings.Contains(res.Why, "нет своего сайта ×1.15") {
+		t.Errorf("Why без множителя:\n%s", res.Why)
+	}
+
+	// site_2gis=1 — свой сайт: множитель 1, Max = 100, части множителя нет.
+	res = Compute(Input{Rating: 3.5, Site2gis: true}, sp, fixtureTime)
+	близко(t, "Max (site_2gis)", res.Max, 100, 1e-9)
+	if strings.Contains(res.Why, "нет своего сайта") {
+		t.Errorf("Why упоминает множитель при наличии сайта:\n%s", res.Why)
+	}
+
+	// site_yandex=1 — то же.
+	res = Compute(Input{Rating: 3.5, SiteYandex: true}, sp, fixtureTime)
+	близко(t, "Max (site_yandex)", res.Max, 100, 1e-9)
+}
+
+// TestSize — точки: 1 = 0.3; 2–3 = 0.6; ≥4 = 1.0; nil → 0 с объяснением.
+func TestSize(t *testing.T) {
+	sp := loadReal(t)
+	cases := []struct {
+		name     string
+		branches *int
+		want     float64
+	}{
+		{"нет данных", nil, 0},
+		{"одна точка", intPtr(1), 3.0}, // 0.3 × 0.10 × 100
+		{"две точки", intPtr(2), 6.0},  // 0.6 × 0.10 × 100
+		{"три точки", intPtr(3), 6.0},
+		{"четыре точки", intPtr(4), 10.0}, // 1.0 × 0.10 × 100
+		{"ноль точек", intPtr(0), 0},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			in := Input{Rating: 3.5, SiteYandex: true, BranchCount: c.branches}
+			res := Compute(in, sp, fixtureTime)
+			близко(t, "Value", res.Value, c.want, 1e-9)
+			if c.branches == nil && !strings.Contains(res.Why, "точки — нет данных о числе точек (0)") {
+				t.Errorf("Why не объясняет отсутствие точек:\n%s", res.Why)
+			}
+		})
+	}
+}
+
+// TestReachability — доступность: телефон+мессенджер = 1.0; один из них = 0.6;
+// ни одного = 0. Вклад = ×0.10×100.
+func TestReachability(t *testing.T) {
+	sp := loadReal(t)
+	cases := []struct {
+		name             string
+		phone, messenger bool
+		want             float64
+	}{
+		{"телефон и мессенджер", true, true, 10.0},
+		{"только телефон", true, false, 6.0},
+		{"только мессенджер", false, true, 6.0},
+		{"ни того ни другого", false, false, 0},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			in := Input{Rating: 3.5, SiteYandex: true, HasPhone: c.phone, HasMessenger: c.messenger}
+			res := Compute(in, sp, fixtureTime)
+			близко(t, "Value", res.Value, c.want, 1e-9)
+		})
+	}
+}
diff --git a/parser/v2/internal/sources/twogis/twogis.go b/parser/v2/internal/sources/twogis/twogis.go
new file mode 100644
index 0000000..eb40306
--- /dev/null
+++ b/parser/v2/internal/sources/twogis/twogis.go
@@ -0,0 +1,33 @@
+// Package twogis — источник 2ГИС v2: URL-шаблоны списка и карточки.
+// Пакет чистый: только сборка строк, сети (fetch, Ф4) и парсинг HTML
+// (ParseList/ParseDetail, Ф3) здесь нет.
+//
+// Шаблоны — ФАКТ v1 (V2-SPEC §2, RECON §4):
+//
+//	list   https://2gis.ru/{city_slug}/search/{rubric} (+/page/{n} при n>1)
+//	detail https://2gis.ru/{city_slug}/firm/{source_id}
+//
+// Кодирование rubric — url.QueryEscape (выбор v2; в эталоне v1 запросы уже
+// приходят в URL-encoded виде, escape-набор совместим). Районов у 2ГИС нет —
+// только базовые рубрики (R6).
+package twogis
+
+import (
+	"net/url"
+	"strconv"
+)
+
+// ListURL собирает URL страницы списка: суффикс `/page/{n}` добавляется
+// только при page > 1 (RECON §4).
+func ListURL(citySlug, rubric string, page int) string {
+	u := "https://2gis.ru/" + citySlug + "/search/" + url.QueryEscape(rubric)
+	if page > 1 {
+		u += "/page/" + strconv.Itoa(page)
+	}
+	return u
+}
+
+// DetailURL собирает URL карточки организации по source_id (RECON §4).
+func DetailURL(citySlug, sourceID string) string {
+	return "https://2gis.ru/" + citySlug + "/firm/" + sourceID
+}
diff --git a/parser/v2/internal/sources/twogis/twogis_test.go b/parser/v2/internal/sources/twogis/twogis_test.go
new file mode 100644
index 0000000..47b15d3
--- /dev/null
+++ b/parser/v2/internal/sources/twogis/twogis_test.go
@@ -0,0 +1,43 @@
+package twogis
+
+import "testing"
+
+// Эталонные строки — ФАКТ v1 (V2-SPEC §2, RECON §4), вшиты в тест
+// независимо от реализации; эталонные файлы v1 в тестах не читаются.
+// %D0%B1%D0%B0... — «барбершоп» в url.QueryEscape (выбор v2 кодирования).
+
+// TestListURL — шаблон списка `https://2gis.ru/{city}/search/{rubric}`,
+// суффикс `/page/{n}` только при page > 1.
+func TestListURL(t *testing.T) {
+	cases := []struct {
+		name             string
+		citySlug, rubric string
+		page             int
+		want             string
+	}{
+		{"страница 1 — без суффикса /page", "kazan", "барбершоп", 1,
+			"https://2gis.ru/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF"},
+		{"страница 0 — как первая, без суффикса", "kazan", "барбершоп", 0,
+			"https://2gis.ru/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF"},
+		{"страница 2 — суффикс /page/2", "kazan", "барбершоп", 2,
+			"https://2gis.ru/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF/page/2"},
+		{"страница 80 — капа max_pages эталона", "kazan", "salon", 80,
+			"https://2gis.ru/kazan/search/salon/page/80"},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			if got := ListURL(c.citySlug, c.rubric, c.page); got != c.want {
+				t.Errorf("ListURL(%q, %q, %d) =\n  %s\nожидалось:\n  %s",
+					c.citySlug, c.rubric, c.page, got, c.want)
+			}
+		})
+	}
+}
+
+// TestDetailURL — шаблон карточки `https://2gis.ru/{city}/firm/{id}` (RECON §4).
+func TestDetailURL(t *testing.T) {
+	const want = "https://2gis.ru/kazan/firm/1234567890"
+	if got := DetailURL("kazan", "1234567890"); got != want {
+		t.Errorf("DetailURL(%q, %q) = %s, ожидалось %s", "kazan", "1234567890", got, want)
+	}
+}
diff --git a/parser/v2/internal/sources/yandex/yandex.go b/parser/v2/internal/sources/yandex/yandex.go
new file mode 100644
index 0000000..687fe41
--- /dev/null
+++ b/parser/v2/internal/sources/yandex/yandex.go
@@ -0,0 +1,42 @@
+// Package yandex — источник Яндекс.Карты v2: URL-шаблоны и форматы джобов.
+// Пакет чистый: только сборка строк, сети (fetch, Ф4) и парсинг HTML
+// (ParseList/ParseDetail, Ф3) здесь нет.
+//
+// Шаблоны — ФАКТ v1 (V2-SPEC §2, RECON §4):
+//
+//	list   https://yandex.ru/maps/{region}/{city_slug}/search/{query}/?page={n}
+//	detail https://yandex.ru/maps/org/{slug}/{id}/
+//
+// Кодирование query — url.QueryEscape (выбор v2; в эталоне v1 запросы уже
+// приходят в URL-encoded виде, escape-набор совместим). Районные джобы (R6):
+// район входит только в query, в orgs/leads не пишется (R10).
+package yandex
+
+import (
+	"net/url"
+	"strconv"
+)
+
+// ListURL собирает URL страницы списка по шаблону v1: query кодируется
+// url.QueryEscape, параметр page присутствует всегда (включая 1).
+func ListURL(region, citySlug, query string, page int) string {
+	return "https://yandex.ru/maps/" + region + "/" + citySlug +
+		"/search/" + url.QueryEscape(query) + "/?page=" + strconv.Itoa(page)
+}
+
+// ListJobRef возвращает reference джоба списка (R6: базовые и районные джобы):
+// query пуст → "rubric#page", иначе "rubric@query#page". В ref query не
+// кодируется — это внутренняя строка jobs.ref, а не URL.
+func ListJobRef(rubric string, query string, page int) string {
+	ref := rubric
+	if query != "" {
+		ref += "@" + query
+	}
+	return ref + "#" + strconv.Itoa(page)
+}
+
+// DetailURL собирает URL карточки организации (RECON §4: card_url
+// начинается с /maps/org/ — шаблон вшит).
+func DetailURL(slug, id string) string {
+	return "https://yandex.ru/maps/org/" + slug + "/" + id + "/"
+}
diff --git a/parser/v2/internal/sources/yandex/yandex_test.go b/parser/v2/internal/sources/yandex/yandex_test.go
new file mode 100644
index 0000000..633ff35
--- /dev/null
+++ b/parser/v2/internal/sources/yandex/yandex_test.go
@@ -0,0 +1,71 @@
+package yandex
+
+import "testing"
+
+// Эталонные строки — ФАКТ v1 (V2-SPEC §2, RECON §4), вшиты в тест
+// независимо от реализации; эталонные файлы v1 в тестах не читаются.
+// %D0%B1%D0%B0... — «барбершоп» в url.QueryEscape (выбор v2 кодирования).
+
+// TestListURL — шаблон списка `https://yandex.ru/maps/{region}/{city}/
+// search/{query}/?page={n}` (RECON §4): query кодируется QueryEscape,
+// page присутствует всегда.
+func TestListURL(t *testing.T) {
+	cases := []struct {
+		name             string
+		region, citySlug string
+		query            string
+		page             int
+		want             string
+	}{
+		{"страница 2 — эталон брифа", "43", "kazan", "барбершоп", 2,
+			"https://yandex.ru/maps/43/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF/?page=2"},
+		{"страница 1 — page присутствует всегда", "43", "kazan", "барбершоп", 1,
+			"https://yandex.ru/maps/43/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF/?page=1"},
+		{"другой регион и город", "51", "makhachkala", "salon", 3,
+			"https://yandex.ru/maps/51/makhachkala/search/salon/?page=3"},
+		{"пробел в запросе", "43", "kazan", "парикмахерские Вахитовский", 1,
+			"https://yandex.ru/maps/43/kazan/search/%D0%BF%D0%B0%D1%80%D0%B8%D0%BA%D0%BC%D0%B0%D1%85%D0%B5%D1%80%D1%81%D0%BA%D0%B8%D0%B5+%D0%92%D0%B0%D1%85%D0%B8%D1%82%D0%BE%D0%B2%D1%81%D0%BA%D0%B8%D0%B9/?page=1"},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			if got := ListURL(c.region, c.citySlug, c.query, c.page); got != c.want {
+				t.Errorf("ListURL(%q, %q, %q, %d) =\n  %s\nожидалось:\n  %s",
+					c.region, c.citySlug, c.query, c.page, got, c.want)
+			}
+		})
+	}
+}
+
+// TestDetailURL — шаблон карточки `https://yandex.ru/maps/org/{slug}/{id}/`
+// (RECON §4, card_url): ведущий слэш в конце — часть шаблона.
+func TestDetailURL(t *testing.T) {
+	const want = "https://yandex.ru/maps/org/izumrud/941756377/"
+	if got := DetailURL("izumrud", "941756377"); got != want {
+		t.Errorf("DetailURL(%q, %q) = %s, ожидалось %s", "izumrud", "941756377", got, want)
+	}
+}
+
+// TestListJobRef — форматы джобов R6: базовые и районные джобы.
+// query пуст → `rubric#page`, иначе `rubric@query#page` (R6).
+func TestListJobRef(t *testing.T) {
+	cases := []struct {
+		name   string
+		rubric string
+		query  string
+		page   int
+		want   string
+	}{
+		{"базовый джоб — без query", "парикмахерские", "", 3, "парикмахерские#3"},
+		{"районный джоб — query через @", "парикмахерские", "парикмахерские Вахитовский", 3,
+			"парикмахерские@парикмахерские Вахитовский#3"},
+		{"страница 1", "барбершоп", "", 1, "барбершоп#1"},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			if got := ListJobRef(c.rubric, c.query, c.page); got != c.want {
+				t.Errorf("ListJobRef(%q, %q, %d) = %q, ожидалось %q",
+					c.rubric, c.query, c.page, got, c.want)
+			}
+		})
+	}
+}
diff --git a/parser/v2/internal/store/schema.go b/parser/v2/internal/store/schema.go
new file mode 100644
index 0000000..0c813a6
--- /dev/null
+++ b/parser/v2/internal/store/schema.go
@@ -0,0 +1,187 @@
+// Схема БД v2 (data/v2.db) — V2-SPEC §8.
+// Базы v1 — docs/RECON §1: runs, jobs, orgs, matches, leads, errors,
+// site_checks (как там); таблицы outcomes/sent_phones не переносятся.
+// Изменения v2:
+//   - orgs: UNIQUE(source, source_id) глобально (не per-run, §4) +
+//     last_review_at TEXT NULL, branch_count INTEGER NULL;
+//   - leads: UNIQUE(fingerprint) (§4) + last_review_at/branch_count/
+//     socials_live/socials_checked; solvency REAL NOT NULL DEFAULT 0;
+//     sent_to_tg/sent_at остаются в схеме, не заполняются (R11);
+//   - matches: UNIQUE(yandex_org_id, twogis_org_id);
+//   - jobs: схема v1 — UNIQUE(run_id, kind, source, ref) + idx_jobs_claim;
+//   - site_checks: key TEXT PK (sha256(query)[:32], R1);
+//   - social_checks: НОВАЯ (R12) — key TEXT PK = sha256(url)[:32],
+//     status 'alive'|'dead'|'unchecked', checked_at TEXT;
+//   - leads_quarantine: наш слой, схема = leads (включая новые поля).
+package store
+
+// schemaSQL — вся схема одним блоком; исполняется при каждом Open,
+// все объекты IF NOT EXISTS — повторный Open идемпотентен.
+const schemaSQL = `
+CREATE TABLE IF NOT EXISTS runs (
+    id INTEGER PRIMARY KEY AUTOINCREMENT,
+    city TEXT,
+    status TEXT DEFAULT 'running',
+    details_prepared INTEGER DEFAULT 0,
+    started_at TEXT,
+    finished_at TEXT,
+    error TEXT
+);
+
+CREATE TABLE IF NOT EXISTS jobs (
+    id INTEGER PRIMARY KEY AUTOINCREMENT,
+    run_id INTEGER,
+    kind TEXT,
+    source TEXT,
+    ref TEXT,
+    payload TEXT DEFAULT '{}',
+    state TEXT DEFAULT 'pending',
+    attempts INTEGER DEFAULT 0,
+    error TEXT,
+    updated_at TEXT,
+    UNIQUE(run_id, kind, source, ref)
+);
+CREATE INDEX IF NOT EXISTS idx_jobs_claim ON jobs(run_id, state, id);
+
+CREATE TABLE IF NOT EXISTS orgs (
+    id INTEGER PRIMARY KEY AUTOINCREMENT,
+    run_id INTEGER,
+    source TEXT,
+    source_id TEXT,
+    name TEXT,
+    name_norm TEXT DEFAULT '',
+    address TEXT DEFAULT '',
+    address_norm TEXT DEFAULT '',
+    district TEXT DEFAULT '',
+    lat REAL DEFAULT 0,
+    lon REAL DEFAULT 0,
+    phones TEXT DEFAULT '[]',
+    rubrics TEXT DEFAULT '[]',
+    rating REAL DEFAULT 0,
+    reviews INTEGER DEFAULT 0,
+    has_site INTEGER DEFAULT 0,
+    site_url TEXT DEFAULT '',
+    card_url TEXT DEFAULT '',
+    details_fetched INTEGER DEFAULT 0,
+    fetched_at TEXT,
+    socials TEXT DEFAULT '[]',
+    bookings TEXT DEFAULT '[]',
+    last_review_at TEXT,
+    branch_count INTEGER,
+    UNIQUE(source, source_id)
+);
+
+CREATE TABLE IF NOT EXISTS matches (
+    id INTEGER PRIMARY KEY AUTOINCREMENT,
+    run_id INTEGER,
+    yandex_org_id INTEGER,
+    twogis_org_id INTEGER,
+    confidence REAL,
+    method TEXT,
+    status TEXT,
+    UNIQUE(yandex_org_id, twogis_org_id)
+);
+CREATE INDEX IF NOT EXISTS idx_matches_run ON matches(run_id);
+
+CREATE TABLE IF NOT EXISTS leads (
+    id INTEGER PRIMARY KEY AUTOINCREMENT,
+    run_id INTEGER,
+    kind TEXT,
+    name TEXT,
+    niche TEXT DEFAULT '',
+    categories TEXT DEFAULT '[]',
+    address TEXT DEFAULT '',
+    district TEXT DEFAULT '',
+    phone TEXT DEFAULT '',
+    socials TEXT DEFAULT '[]',
+    bookings TEXT DEFAULT '[]',
+    rating REAL,
+    reviews INTEGER,
+    site_yandex INTEGER,
+    site_2gis INTEGER,
+    yandex_url TEXT,
+    twogis_url TEXT,
+    confidence REAL,
+    score REAL,
+    value REAL,
+    tier TEXT,
+    why TEXT,
+    has_phone INTEGER,
+    fingerprint TEXT,
+    sent_to_tg INTEGER,
+    sent_at TEXT,
+    created_at TEXT,
+    solvency REAL NOT NULL DEFAULT 0,
+    solvency_why TEXT DEFAULT '',
+    last_review_at TEXT,
+    branch_count INTEGER,
+    socials_live INTEGER,
+    socials_checked INTEGER,
+    UNIQUE(fingerprint)
+);
+CREATE INDEX IF NOT EXISTS idx_leads_tier ON leads(run_id, tier, score);
+CREATE INDEX IF NOT EXISTS idx_leads_tg ON leads(fingerprint, sent_to_tg);
+CREATE INDEX IF NOT EXISTS idx_leads_run ON leads(run_id, kind, has_phone);
+
+-- Карантин: наш слой (RECON §1), схема = leads включая новые поля v2 (§8).
+CREATE TABLE IF NOT EXISTS leads_quarantine (
+    id INTEGER PRIMARY KEY AUTOINCREMENT,
+    run_id INTEGER,
+    kind TEXT,
+    name TEXT,
+    niche TEXT DEFAULT '',
+    categories TEXT DEFAULT '[]',
+    address TEXT DEFAULT '',
+    district TEXT DEFAULT '',
+    phone TEXT DEFAULT '',
+    socials TEXT DEFAULT '[]',
+    bookings TEXT DEFAULT '[]',
+    rating REAL,
+    reviews INTEGER,
+    site_yandex INTEGER,
+    site_2gis INTEGER,
+    yandex_url TEXT,
+    twogis_url TEXT,
+    confidence REAL,
+    score REAL,
+    value REAL,
+    tier TEXT,
+    why TEXT,
+    has_phone INTEGER,
+    fingerprint TEXT,
+    sent_to_tg INTEGER,
+    sent_at TEXT,
+    created_at TEXT,
+    solvency REAL NOT NULL DEFAULT 0,
+    solvency_why TEXT DEFAULT '',
+    last_review_at TEXT,
+    branch_count INTEGER,
+    socials_live INTEGER,
+    socials_checked INTEGER,
+    UNIQUE(fingerprint)
+);
+
+CREATE TABLE IF NOT EXISTS errors (
+    id INTEGER PRIMARY KEY AUTOINCREMENT,
+    run_id INTEGER,
+    stage TEXT,
+    source TEXT,
+    ref TEXT,
+    message TEXT,
+    created_at TEXT
+);
+
+CREATE TABLE IF NOT EXISTS site_checks (
+    key TEXT PRIMARY KEY,
+    query TEXT DEFAULT '',
+    status TEXT,
+    url TEXT DEFAULT '',
+    checked_at TEXT
+);
+
+CREATE TABLE IF NOT EXISTS social_checks (
+    key TEXT PRIMARY KEY,
+    status TEXT,
+    checked_at TEXT
+);
+`
diff --git a/parser/v2/internal/store/store.go b/parser/v2/internal/store/store.go
new file mode 100644
index 0000000..aa88c0d
--- /dev/null
+++ b/parser/v2/internal/store/store.go
@@ -0,0 +1,390 @@
+// Package store — слой хранения v2: схема V2-SPEC §8 и идемпотентные
+// upsert-ы. Драйвер modernc.org/sqlite (без CGO); в тестах — только
+// временные БД, эталонный parser/data/scraper.db не используется.
+// Ключи идемпотентности (§4): orgs — (source, source_id) глобально,
+// leads — fingerprint, matches — (yandex_org_id, twogis_org_id),
+// site_checks/social_checks — key. Время в БД — RFC3339 UTC («Z»).
+package store
+
+import (
+	"database/sql"
+	"encoding/json"
+	"errors"
+	"time"
+
+	_ "modernc.org/sqlite" // драйвер "sqlite", без CGO (§8)
+)
+
+// Org — строка orgs (§8); phones/rubrics/socials/bookings — JSON-массивы TEXT.
+// last_review_at/branch_count — NULL, если источник не отдаёт (§5).
+type Org struct {
+	ID             int64
+	RunID          int64
+	Source         string
+	SourceID       string
+	Name           string
+	NameNorm       string
+	Address        string
+	AddressNorm    string
+	District       string
+	Lat            float64
+	Lon            float64
+	Phones         []string // в БД — JSON-массив TEXT
+	Rubrics        []string // в БД — JSON-массив TEXT
+	Socials        []string // в БД — JSON-массив TEXT
+	Bookings       []string // в БД — JSON-массив TEXT
+	Rating         float64
+	Reviews        int
+	HasSite        bool
+	SiteURL        string
+	CardURL        string
+	DetailsFetched bool
+	FetchedAt      time.Time
+	LastReviewAt   *time.Time
+	BranchCount    *int
+}
+
+// Lead — строка leads (§5/§8). District всегда ” (R10); Score/Value = solvency
+// (R2); SentToTg всегда false (R11), sent_at в БД остаётся NULL (поля в
+// структуре нет); SocialsLive/SocialsChecked — только БД (R12), в экспорты
+// не входят.
+type Lead struct {
+	ID             int64
+	RunID          int64
+	Kind           string
+	Name           string
+	Niche          string
+	Categories     []string
+	Socials        []string
+	Bookings       []string
+	Address        string
+	District       string // всегда '' (R10)
+	Phone          string
+	Rating         float64
+	Reviews        int
+	SiteYandex     bool
+	Site2gis       bool
+	YandexURL      string
+	TwogisURL      string
+	Confidence     float64
+	Score          float64 // = solvency (R2)
+	Value          float64 // = solvency (R2)
+	Tier           string
+	Why            string
+	HasPhone       bool
+	SentToTg       bool // всегда false (R11)
+	Fingerprint    string
+	CreatedAt      time.Time
+	Solvency       float64 // NOT NULL DEFAULT 0 в схеме (§8)
+	SolvencyWhy    string
+	SocialsLive    int // только БД (R12), в экспорты не входят
+	SocialsChecked int // только БД (R12), в экспорты не входят
+	LastReviewAt   *time.Time
+	BranchCount    *int
+}
+
+// Match — запись matches (без id/run_id: id автоинкремент, run_id берётся
+// текущий — см. currentRunIDExpr).
+type Match struct {
+	YandexOrgID int64
+	TwogisOrgID int64
+	Confidence  float64
+	Method      string
+	Status      string
+}
+
+// SiteCheck — запись site_checks; key = sha256(query)[:32 hex] (R1).
+type SiteCheck struct {
+	Key       string
+	Query     string
+	Status    string // found|not_found|inconclusive
+	URL       string
+	CheckedAt time.Time
+}
+
+// SocialCheck — запись social_checks (R12); key = sha256(url)[:32 hex].
+type SocialCheck struct {
+	Key       string
+	Status    string // alive|dead|unchecked
+	CheckedAt time.Time
+}
+
+// Store — открытая БД со схемой §8.
+type Store struct {
+	db *sql.DB
+}
+
+// currentRunIDExpr — run_id для записей, у которых прогон не передаётся
+// явно (matches, errors): текущий (последний созданный) прогон; 0, если
+// прогонов ещё нет.
+const currentRunIDExpr = `(SELECT COALESCE(MAX(id), 0) FROM runs)`
+
+// Open открывает БД по пути и создаёт схему §8 (идемпотентно).
+// Для тестов путь должен указывать в t.TempDir().
+func Open(path string) (*Store, error) {
+	db, err := sql.Open("sqlite", path)
+	if err != nil {
+		return nil, err
+	}
+	// Ждать блокировку записи до 5 с (два писателя в один момент — не ошибка).
+	if _, err := db.Exec(`PRAGMA busy_timeout = 5000`); err != nil {
+		db.Close()
+		return nil, err
+	}
+	if _, err := db.Exec(schemaSQL); err != nil {
+		db.Close()
+		return nil, err
+	}
+	return &Store{db: db}, nil
+}
+
+// Close закрывает БД.
+func (s *Store) Close() error {
+	return s.db.Close()
+}
+
+// formatTime — RFC3339 UTC («Z»), формат created_at/checked_at эталона (§5).
+func formatTime(t time.Time) string {
+	return t.UTC().Format(time.RFC3339)
+}
+
+// timeOrNull — nil → SQL NULL, иначе RFC3339-строка.
+func timeOrNull(t *time.Time) any {
+	if t == nil {
+		return nil
+	}
+	return formatTime(*t)
+}
+
+// marshalStrings — JSON-массив строк; пустой/nil → '[]' (дефолт колонок).
+func marshalStrings(v []string) string {
+	if len(v) == 0 {
+		return "[]"
+	}
+	b, err := json.Marshal(v)
+	if err != nil {
+		// []string не может дать ошибку маршалинга; защищаемся дефолтом.
+		return "[]"
+	}
+	return string(b)
+}
+
+// parseTime — чтение RFC3339 из БД; пустая строка → нулевое время.
+func parseTime(s string) (time.Time, error) {
+	if s == "" {
+		return time.Time{}, nil
+	}
+	return time.Parse(time.RFC3339, s)
+}
+
+// UpsertOrg вставляет организацию; повтор по UNIQUE(source, source_id) —
+// обновление строки, fetched_at берётся из записи (у повторов он новее, §4).
+func (s *Store) UpsertOrg(o Org) error {
+	fetchedAt := o.FetchedAt
+	if fetchedAt.IsZero() {
+		fetchedAt = time.Now()
+	}
+	const q = `INSERT INTO orgs (
+		run_id, source, source_id, name, name_norm, address, address_norm,
+		district, lat, lon, phones, rubrics, socials, bookings, rating,
+		reviews, has_site, site_url, card_url, details_fetched, fetched_at,
+		last_review_at, branch_count
+	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
+	ON CONFLICT(source, source_id) DO UPDATE SET
+		run_id = excluded.run_id,
+		name = excluded.name,
+		name_norm = excluded.name_norm,
+		address = excluded.address,
+		address_norm = excluded.address_norm,
+		district = excluded.district,
+		lat = excluded.lat,
+		lon = excluded.lon,
+		phones = excluded.phones,
+		rubrics = excluded.rubrics,
+		socials = excluded.socials,
+		bookings = excluded.bookings,
+		rating = excluded.rating,
+		reviews = excluded.reviews,
+		has_site = excluded.has_site,
+		site_url = excluded.site_url,
+		card_url = excluded.card_url,
+		details_fetched = excluded.details_fetched,
+		fetched_at = excluded.fetched_at,
+		last_review_at = excluded.last_review_at,
+		branch_count = excluded.branch_count`
+	_, err := s.db.Exec(q,
+		o.RunID, o.Source, o.SourceID, o.Name, o.NameNorm, o.Address, o.AddressNorm,
+		o.District, o.Lat, o.Lon, marshalStrings(o.Phones), marshalStrings(o.Rubrics),
+		marshalStrings(o.Socials), marshalStrings(o.Bookings), o.Rating,
+		o.Reviews, b2i(o.HasSite), o.SiteURL, o.CardURL, b2i(o.DetailsFetched),
+		formatTime(fetchedAt), timeOrNull(o.LastReviewAt), intOrNull(o.BranchCount),
+	)
+	return err
+}
+
+// UpsertLead вставляет лид; повтор по UNIQUE(fingerprint) — обновление данных
+// и run_id последнего прогона (§4). id и created_at при этом не меняются
+// (created_at — время первой вставки); sent_at не пишется вовсе (R11: NULL).
+func (s *Store) UpsertLead(l Lead) error {
+	createdAt := l.CreatedAt
+	if createdAt.IsZero() {
+		createdAt = time.Now()
+	}
+	const q = `INSERT INTO leads (
+		run_id, kind, name, niche, categories, address, district, phone,
+		socials, bookings, rating, reviews, site_yandex, site_2gis,
+		yandex_url, twogis_url, confidence, score, value, tier, why,
+		has_phone, sent_to_tg, fingerprint, created_at, solvency,
+		solvency_why, last_review_at, branch_count, socials_live,
+		socials_checked
+	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
+	ON CONFLICT(fingerprint) DO UPDATE SET
+		run_id = excluded.run_id,
+		kind = excluded.kind,
+		name = excluded.name,
+		niche = excluded.niche,
+		categories = excluded.categories,
+		address = excluded.address,
+		district = excluded.district,
+		phone = excluded.phone,
+		socials = excluded.socials,
+		bookings = excluded.bookings,
+		rating = excluded.rating,
+		reviews = excluded.reviews,
+		site_yandex = excluded.site_yandex,
+		site_2gis = excluded.site_2gis,
+		yandex_url = excluded.yandex_url,
+		twogis_url = excluded.twogis_url,
+		confidence = excluded.confidence,
+		score = excluded.score,
+		value = excluded.value,
+		tier = excluded.tier,
+		why = excluded.why,
+		has_phone = excluded.has_phone,
+		sent_to_tg = excluded.sent_to_tg,
+		solvency = excluded.solvency,
+		solvency_why = excluded.solvency_why,
+		last_review_at = excluded.last_review_at,
+		branch_count = excluded.branch_count,
+		socials_live = excluded.socials_live,
+		socials_checked = excluded.socials_checked`
+	_, err := s.db.Exec(q,
+		l.RunID, l.Kind, l.Name, l.Niche, marshalStrings(l.Categories),
+		l.Address, l.District, l.Phone,
+		marshalStrings(l.Socials), marshalStrings(l.Bookings),
+		l.Rating, l.Reviews, b2i(l.SiteYandex), b2i(l.Site2gis),
+		l.YandexURL, l.TwogisURL, l.Confidence, l.Score, l.Value,
+		l.Tier, l.Why, b2i(l.HasPhone), b2i(l.SentToTg),
+		l.Fingerprint, formatTime(createdAt), l.Solvency,
+		l.SolvencyWhy, timeOrNull(l.LastReviewAt), intOrNull(l.BranchCount),
+		l.SocialsLive, l.SocialsChecked,
+	)
+	return err
+}
+
+// UpsertMatch вставляет пару матчинга; повтор по
+// UNIQUE(yandex_org_id, twogis_org_id) — обновление (§4). run_id — текущий
+// прогон (currentRunIDExpr).
+func (s *Store) UpsertMatch(m Match) error {
+	const q = `INSERT INTO matches
+		(run_id, yandex_org_id, twogis_org_id, confidence, method, status)
+	VALUES (` + currentRunIDExpr + `, ?, ?, ?, ?, ?)
+	ON CONFLICT(yandex_org_id, twogis_org_id) DO UPDATE SET
+		run_id = excluded.run_id,
+		confidence = excluded.confidence,
+		method = excluded.method,
+		status = excluded.status`
+	_, err := s.db.Exec(q, m.YandexOrgID, m.TwogisOrgID, m.Confidence, m.Method, m.Status)
+	return err
+}
+
+// AddError пишет ошибку fetch после ретраев (стадии list/detail, §3);
+// run_id — текущий прогон, created_at — сейчас.
+func (s *Store) AddError(stage, source, ref, msg string) error {
+	const q = `INSERT INTO errors (run_id, stage, source, ref, message, created_at)
+		VALUES (` + currentRunIDExpr + `, ?, ?, ?, ?, ?)`
+	_, err := s.db.Exec(q, stage, source, ref, msg, formatTime(time.Now()))
+	return err
+}
+
+// SiteCheck возвращает запись кэша site_checks по key; found=false, если нет.
+func (s *Store) SiteCheck(key string) (*SiteCheck, bool, error) {
+	const q = `SELECT query, status, url, checked_at FROM site_checks WHERE key = ?`
+	var c SiteCheck
+	c.Key = key
+	var checkedAt string
+	err := s.db.QueryRow(q, key).Scan(&c.Query, &c.Status, &c.URL, &checkedAt)
+	if errors.Is(err, sql.ErrNoRows) {
+		return nil, false, nil
+	}
+	if err != nil {
+		return nil, false, err
+	}
+	t, err := parseTime(checkedAt)
+	if err != nil {
+		return nil, false, err
+	}
+	c.CheckedAt = t
+	return &c, true, nil
+}
+
+// PutSiteCheck пишет/обновляет запись кэша site_checks (UNIQUE(key)).
+func (s *Store) PutSiteCheck(c SiteCheck) error {
+	const q = `INSERT INTO site_checks (key, query, status, url, checked_at)
+		VALUES (?, ?, ?, ?, ?)
+	ON CONFLICT(key) DO UPDATE SET
+		query = excluded.query,
+		status = excluded.status,
+		url = excluded.url,
+		checked_at = excluded.checked_at`
+	_, err := s.db.Exec(q, c.Key, c.Query, c.Status, c.URL, formatTime(c.CheckedAt))
+	return err
+}
+
+// SocialCheck возвращает запись кэша social_checks по key; found=false, если нет.
+func (s *Store) SocialCheck(key string) (*SocialCheck, bool, error) {
+	const q = `SELECT status, checked_at FROM social_checks WHERE key = ?`
+	var c SocialCheck
+	c.Key = key
+	var checkedAt string
+	err := s.db.QueryRow(q, key).Scan(&c.Status, &checkedAt)
+	if errors.Is(err, sql.ErrNoRows) {
+		return nil, false, nil
+	}
+	if err != nil {
+		return nil, false, err
+	}
+	t, err := parseTime(checkedAt)
+	if err != nil {
+		return nil, false, err
+	}
+	c.CheckedAt = t
+	return &c, true, nil
+}
+
+// PutSocialCheck пишет/обновляет запись кэша social_checks (UNIQUE(key)).
+func (s *Store) PutSocialCheck(c SocialCheck) error {
+	const q = `INSERT INTO social_checks (key, status, checked_at)
+		VALUES (?, ?, ?)
+	ON CONFLICT(key) DO UPDATE SET
+		status = excluded.status,
+		checked_at = excluded.checked_at`
+	_, err := s.db.Exec(q, c.Key, c.Status, formatTime(c.CheckedAt))
+	return err
+}
+
+// b2i — bool в 0/1 для INTEGER-колонок (has_site, sent_to_tg, …).
+func b2i(b bool) int {
+	if b {
+		return 1
+	}
+	return 0
+}
+
+// intOrNull — nil → SQL NULL (branch_count не определяется источником, §5).
+func intOrNull(v *int) any {
+	if v == nil {
+		return nil
+	}
+	return *v
+}
diff --git a/parser/v2/internal/store/store_test.go b/parser/v2/internal/store/store_test.go
new file mode 100644
index 0000000..08490b6
--- /dev/null
+++ b/parser/v2/internal/store/store_test.go
@@ -0,0 +1,407 @@
+// Тесты пакета store: схема §8 создаётся, upsert-ы идемпотентны,
+// кэши проверок читаются/пишутся. Только временные БД (t.TempDir()),
+// эталонный scraper.db тестами не затрагивается.
+package store
+
+import (
+	"database/sql"
+	"testing"
+	"time"
+)
+
+// openTemp открывает БД во временном каталоге и закрывает её по завершении теста.
+func openTemp(t *testing.T) *Store {
+	t.Helper()
+	s, err := Open(t.TempDir() + "/test.db")
+	if err != nil {
+		t.Fatalf("Open: %v", err)
+	}
+	t.Cleanup(func() { s.Close() })
+	return s
+}
+
+// tableColumns возвращает набор колонок таблицы через pragma table_info.
+func tableColumns(t *testing.T, db *sql.DB, table string) map[string]bool {
+	t.Helper()
+	rows, err := db.Query("PRAGMA table_info(" + table + ")")
+	if err != nil {
+		t.Fatalf("PRAGMA table_info(%s): %v", table, err)
+	}
+	defer rows.Close()
+	cols := map[string]bool{}
+	for rows.Next() {
+		var cid int
+		var name, typ string
+		var notNull, pk int
+		var dflt sql.NullString
+		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
+			t.Fatalf("scan table_info(%s): %v", table, err)
+		}
+		cols[name] = true
+	}
+	if err := rows.Err(); err != nil {
+		t.Fatalf("table_info(%s): %v", table, err)
+	}
+	return cols
+}
+
+func TestOpenCreatesSchema(t *testing.T) {
+	s := openTemp(t)
+
+	// Все 9 таблиц §8 должны существовать.
+	for _, table := range []string{
+		"runs", "jobs", "orgs", "matches", "leads",
+		"leads_quarantine", "errors", "site_checks", "social_checks",
+	} {
+		var name string
+		err := s.db.QueryRow(
+			`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table,
+		).Scan(&name)
+		if err != nil {
+			t.Fatalf("таблица %s не создана: %v", table, err)
+		}
+	}
+
+	// Новые колонки v2 в orgs.
+	orgsCols := tableColumns(t, s.db, "orgs")
+	for _, c := range []string{"last_review_at", "branch_count", "source", "source_id", "phones", "socials", "bookings"} {
+		if !orgsCols[c] {
+			t.Errorf("orgs: нет колонки %s", c)
+		}
+	}
+
+	// Новые колонки v2 в leads (+ поля v1).
+	leadsCols := tableColumns(t, s.db, "leads")
+	for _, c := range []string{
+		"solvency", "solvency_why", "last_review_at", "branch_count",
+		"socials_live", "socials_checked", "fingerprint", "sent_to_tg", "sent_at",
+	} {
+		if !leadsCols[c] {
+			t.Errorf("leads: нет колонки %s", c)
+		}
+	}
+
+	// leads_quarantine: схема = leads (§8).
+	qCols := tableColumns(t, s.db, "leads_quarantine")
+	for c := range leadsCols {
+		if !qCols[c] {
+			t.Errorf("leads_quarantine: нет колонки %s из leads", c)
+		}
+	}
+	for c := range qCols {
+		if !leadsCols[c] {
+			t.Errorf("leads_quarantine: лишняя колонка %s", c)
+		}
+	}
+
+	// Индекс claim-очереди jobs (RECON §1).
+	var idx string
+	if err := s.db.QueryRow(
+		`SELECT name FROM sqlite_master WHERE type='index' AND name='idx_jobs_claim'`,
+	).Scan(&idx); err != nil {
+		t.Errorf("индекс idx_jobs_claim не создан: %v", err)
+	}
+}
+
+func TestUpsertOrgIdempotent(t *testing.T) {
+	s := openTemp(t)
+
+	first := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
+	second := first.Add(time.Hour)
+	org := Org{
+		RunID: 1, Source: "yandex", SourceID: "123", Name: "Шоколад",
+		NameNorm: "шоколад", Address: "ул. Баумана, 1", AddressNorm: "ул баумана 1",
+		District: "", Lat: 55.79, Lon: 49.11,
+		Phones: []string{"78432911016"}, Rubrics: []string{"кафе"}, Socials: []string{},
+		Bookings: nil, Rating: 4.9, Reviews: 59,
+		HasSite: false, SiteURL: "", CardURL: "https://yandex.ru/maps/org/123",
+		DetailsFetched: true, FetchedAt: first,
+		LastReviewAt: nil, BranchCount: nil,
+	}
+	if err := s.UpsertOrg(org); err != nil {
+		t.Fatalf("UpsertOrg 1: %v", err)
+	}
+
+	// Повтор того же (source, source_id) с более свежим fetched_at — обновление, не дубль.
+	org.FetchedAt = second
+	org.Rating = 4.8
+	org.LastReviewAt = &second
+	branches := 2
+	org.BranchCount = &branches
+	if err := s.UpsertOrg(org); err != nil {
+		t.Fatalf("UpsertOrg 2: %v", err)
+	}
+
+	var count int
+	if err := s.db.QueryRow(`SELECT COUNT(*) FROM orgs`).Scan(&count); err != nil {
+		t.Fatalf("COUNT: %v", err)
+	}
+	if count != 1 {
+		t.Fatalf("orgs строк = %d, хочу 1", count)
+	}
+
+	var fetchedAt string
+	var rating float64
+	var lastReviewAt sql.NullString
+	var branchCount sql.NullInt64
+	var phones string
+	err := s.db.QueryRow(
+		`SELECT fetched_at, rating, last_review_at, branch_count, phones FROM orgs WHERE source='yandex' AND source_id='123'`,
+	).Scan(&fetchedAt, &rating, &lastReviewAt, &branchCount, &phones)
+	if err != nil {
+		t.Fatalf("select orgs: %v", err)
+	}
+	if fetchedAt != formatTime(second) {
+		t.Errorf("fetched_at = %q, хочу время второго апсерта %q", fetchedAt, formatTime(second))
+	}
+	if rating != 4.8 {
+		t.Errorf("rating = %v, хочу обновлённое 4.8", rating)
+	}
+	if !lastReviewAt.Valid || lastReviewAt.String != formatTime(second) {
+		t.Errorf("last_review_at = %v, хочу %q", lastReviewAt, formatTime(second))
+	}
+	if !branchCount.Valid || branchCount.Int64 != 2 {
+		t.Errorf("branch_count = %v, хочу 2", branchCount)
+	}
+	if phones != `["78432911016"]` {
+		t.Errorf("phones = %q, хочу JSON-массив", phones)
+	}
+}
+
+func TestUpsertLeadIdempotent(t *testing.T) {
+	s := openTemp(t)
+
+	created := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
+	lead := Lead{
+		RunID: 1, Kind: "single", Name: "Шоколад", Niche: "кофейни",
+		Categories: []string{"кофе"}, Socials: []string{"https://t.me/x"},
+		Bookings: []string{},
+		Address:  "ул. Баумана, 1", District: "", Phone: "78432911016",
+		Rating: 4.9, Reviews: 59,
+		SiteYandex: false, Site2gis: false,
+		YandexURL: "https://yandex.ru/maps/org/1", TwogisURL: "",
+		Confidence: 0, Score: 61.8, Value: 61.8,
+		Tier: "A", Why: "solvency 61.8/115",
+		HasPhone: true, SentToTg: false,
+		Fingerprint: "abcdef0123456789", CreatedAt: created,
+		Solvency: 61.8, SolvencyWhy: "итог",
+		SocialsLive: 1, SocialsChecked: 1,
+		LastReviewAt: nil, BranchCount: nil,
+	}
+	if err := s.UpsertLead(lead); err != nil {
+		t.Fatalf("UpsertLead 1: %v", err)
+	}
+
+	// Повтор того же fingerprint — обновление данных + run_id последнего прогона.
+	lead.RunID = 7
+	lead.Solvency = 70.5
+	lead.Tier = "A"
+	if err := s.UpsertLead(lead); err != nil {
+		t.Fatalf("UpsertLead 2: %v", err)
+	}
+
+	var count int
+	var runID int64
+	var solvency float64
+	var createdAt string
+	err := s.db.QueryRow(
+		`SELECT COUNT(*), run_id, solvency, created_at FROM leads WHERE fingerprint='abcdef0123456789'`,
+	).Scan(&count, &runID, &solvency, &createdAt)
+	if err != nil {
+		t.Fatalf("select leads: %v", err)
+	}
+	if count != 1 {
+		t.Fatalf("leads строк = %d, хочу 1", count)
+	}
+	if runID != 7 {
+		t.Errorf("run_id = %d, хочу 7 (последний прогон)", runID)
+	}
+	if solvency != 70.5 {
+		t.Errorf("solvency = %v, хочу обновлённое 70.5", solvency)
+	}
+	if createdAt != formatTime(created) {
+		t.Errorf("created_at = %q, хочу %q (время первой вставки)", createdAt, formatTime(created))
+	}
+
+	// Вставка без значения: solvency NOT NULL DEFAULT 0 → в БД ровно 0, не NULL.
+	noSolvency := lead
+	noSolvency.Fingerprint = "fedcba9876543210"
+	noSolvency.Solvency = 0
+	if err := s.UpsertLead(noSolvency); err != nil {
+		t.Fatalf("UpsertLead без solvency: %v", err)
+	}
+	var zero sql.NullFloat64
+	if err := s.db.QueryRow(
+		`SELECT solvency FROM leads WHERE fingerprint='fedcba9876543210'`,
+	).Scan(&zero); err != nil {
+		t.Fatalf("select solvency: %v", err)
+	}
+	if !zero.Valid || zero.Float64 != 0 {
+		t.Errorf("solvency = %v, хочу 0 (NOT NULL DEFAULT 0)", zero)
+	}
+}
+
+// Схемный тест: пинит САМУ ДДЛ leads.solvency — NOT NULL DEFAULT 0 (§8).
+// API-тесты выше пишут solvency явным параметром и не задействуют DEFAULT,
+// поэтому требование брифа проверяется напрямую по pragma table_info
+// плюс сырой INSERT без колонки.
+func TestLeadsSolvencySchemaDefault(t *testing.T) {
+	s := openTemp(t)
+
+	// 1) PRAGMA table_info(leads): notnull=1, dflt_value='0'.
+	rows, err := s.db.Query(`PRAGMA table_info(leads)`)
+	if err != nil {
+		t.Fatalf("PRAGMA table_info(leads): %v", err)
+	}
+	defer rows.Close()
+	found := false
+	for rows.Next() {
+		var cid int
+		var name, typ string
+		var notNull, pk int
+		var dflt sql.NullString
+		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
+			t.Fatalf("scan table_info(leads): %v", err)
+		}
+		if name != "solvency" {
+			continue
+		}
+		found = true
+		if notNull != 1 {
+			t.Errorf("leads.solvency: notnull = %d, хочу 1 (NOT NULL)", notNull)
+		}
+		if !dflt.Valid || dflt.String != "0" {
+			t.Errorf("leads.solvency: dflt_value = %v, хочу '0'", dflt)
+		}
+	}
+	if err := rows.Err(); err != nil {
+		t.Fatalf("table_info(leads): %v", err)
+	}
+	if !found {
+		t.Fatalf("leads: колонка solvency не найдена")
+	}
+
+	// 2) Сырой INSERT без колонки solvency: значение из DEFAULT — ровно 0.
+	if _, err := s.db.Exec(
+		`INSERT INTO leads (fingerprint, run_id, kind, name) VALUES ('0000000000000001', 1, 'single', 'X')`,
+	); err != nil {
+		t.Fatalf("raw insert: %v", err)
+	}
+	var solvency sql.NullFloat64
+	if err := s.db.QueryRow(
+		`SELECT solvency FROM leads WHERE fingerprint='0000000000000001'`,
+	).Scan(&solvency); err != nil {
+		t.Fatalf("select solvency: %v", err)
+	}
+	if !solvency.Valid || solvency.Float64 != 0 {
+		t.Errorf("solvency по DEFAULT = %v, хочу 0 NOT NULL", solvency)
+	}
+}
+
+func TestUpsertMatchIdempotent(t *testing.T) {
+	s := openTemp(t)
+
+	m := Match{YandexOrgID: 10, TwogisOrgID: 20, Confidence: 0.98, Method: "phone", Status: "matched"}
+	if err := s.UpsertMatch(m); err != nil {
+		t.Fatalf("UpsertMatch 1: %v", err)
+	}
+	m.Confidence = 0.93
+	m.Method = "coords+name"
+	if err := s.UpsertMatch(m); err != nil {
+		t.Fatalf("UpsertMatch 2: %v", err)
+	}
+
+	var count int
+	var confidence float64
+	var method string
+	if err := s.db.QueryRow(
+		`SELECT COUNT(*), confidence, method FROM matches WHERE yandex_org_id=10 AND twogis_org_id=20`,
+	).Scan(&count, &confidence, &method); err != nil {
+		t.Fatalf("select matches: %v", err)
+	}
+	if count != 1 {
+		t.Fatalf("matches строк = %d, хочу 1", count)
+	}
+	if confidence != 0.93 || method != "coords+name" {
+		t.Errorf("confidence/method = %v/%q, хочу обновлённые 0.93/coords+name", confidence, method)
+	}
+}
+
+func TestSiteCheckRoundtrip(t *testing.T) {
+	s := openTemp(t)
+
+	if c, found, err := s.SiteCheck("missing"); err != nil || found || c != nil {
+		t.Fatalf("отсутствующий ключ: got (%v, %v, %v), хочу (nil, false, nil)", c, found, err)
+	}
+
+	checked := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
+	want := SiteCheck{Key: "0123456789abcdef0123456789abcdef", Query: "\"Шоколад +7 843 291-10-16\"", Status: "found", URL: "https://chocolad.ru", CheckedAt: checked}
+	if err := s.PutSiteCheck(want); err != nil {
+		t.Fatalf("PutSiteCheck: %v", err)
+	}
+
+	// Повтор с тем же key — обновление (UNIQUE(key)).
+	want.Status = "not_found"
+	if err := s.PutSiteCheck(want); err != nil {
+		t.Fatalf("PutSiteCheck повтор: %v", err)
+	}
+
+	got, found, err := s.SiteCheck(want.Key)
+	if err != nil || !found {
+		t.Fatalf("SiteCheck: got (%v, %v, %v), хочу запись без ошибки", got, found, err)
+	}
+	if got.Key != want.Key || got.Query != want.Query || got.Status != "not_found" || got.URL != want.URL {
+		t.Errorf("SiteCheck = %+v, хочу %+v", got, want)
+	}
+	if !got.CheckedAt.Equal(checked) {
+		t.Errorf("CheckedAt = %v, хочу %v", got.CheckedAt, checked)
+	}
+}
+
+func TestSocialCheckRoundtrip(t *testing.T) {
+	s := openTemp(t)
+
+	if c, found, err := s.SocialCheck("missing"); err != nil || found || c != nil {
+		t.Fatalf("отсутствующий ключ: got (%v, %v, %v), хочу (nil, false, nil)", c, found, err)
+	}
+
+	checked := time.Date(2026, 12, 1, 9, 40, 0, 0, time.UTC)
+	want := SocialCheck{Key: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Status: "dead", CheckedAt: checked}
+	if err := s.PutSocialCheck(want); err != nil {
+		t.Fatalf("PutSocialCheck: %v", err)
+	}
+	// Повтор — обновление (UNIQUE(key)).
+	want.Status = "alive"
+	if err := s.PutSocialCheck(want); err != nil {
+		t.Fatalf("PutSocialCheck повтор: %v", err)
+	}
+
+	got, found, err := s.SocialCheck(want.Key)
+	if err != nil || !found {
+		t.Fatalf("SocialCheck: got (%v, %v, %v), хочу запись без ошибки", got, found, err)
+	}
+	if got.Key != want.Key || got.Status != "alive" || !got.CheckedAt.Equal(checked) {
+		t.Errorf("SocialCheck = %+v, хочу %+v", got, want)
+	}
+}
+
+func TestAddError(t *testing.T) {
+	s := openTemp(t)
+
+	if err := s.AddError("list", "yandex", "кафе@район#3", "fetch after retries: http 502"); err != nil {
+		t.Fatalf("AddError: %v", err)
+	}
+
+	var stage, source, ref, msg, createdAt string
+	if err := s.db.QueryRow(
+		`SELECT stage, source, ref, message, created_at FROM errors LIMIT 1`,
+	).Scan(&stage, &source, &ref, &msg, &createdAt); err != nil {
+		t.Fatalf("select errors: %v", err)
+	}
+	if stage != "list" || source != "yandex" || ref != "кафе@район#3" || msg != "fetch after retries: http 502" {
+		t.Errorf("errors строка = (%q,%q,%q,%q), неожиданно", stage, source, ref, msg)
+	}
+	if createdAt == "" {
+		t.Errorf("created_at пуст")
+	}
+}
diff --git a/parser/v2/internal/threshold/threshold.go b/parser/v2/internal/threshold/threshold.go
new file mode 100644
index 0000000..42fc414
--- /dev/null
+++ b/parser/v2/internal/threshold/threshold.go
@@ -0,0 +1,28 @@
+// Package threshold — единый порог допуска R5 (V2-SPEC §3): лид проходит в
+// разбор, если отзывов не меньше minReviews И рейтинг не меньше minRating.
+// Обе границы включительные: ровно minReviews отзывов и ровно minRating
+// проходят. Пакет чистый, I/O не выполняет.
+package threshold
+
+import "fmt"
+
+// Pass сообщает, проходит ли лид порог R5: обе границы включительные.
+func Pass(reviews int, rating float64, minReviews int, minRating float64) bool {
+	return reviews >= minReviews && rating >= minRating
+}
+
+// RejectReason возвращает "" для проходящего порог лида, иначе причину отсева
+// по-русски (для why/логов). Если нарушены оба условия, перечисляются оба.
+func RejectReason(reviews int, rating float64, minReviews int, minRating float64) string {
+	reason := ""
+	if reviews < minReviews {
+		reason = fmt.Sprintf("отзывов %d < порога %d", reviews, minReviews)
+	}
+	if rating < minRating {
+		if reason != "" {
+			reason += "; "
+		}
+		reason += fmt.Sprintf("рейтинг %.2f ниже порога %.2f", rating, minRating)
+	}
+	return reason
+}
diff --git a/parser/v2/internal/threshold/threshold_test.go b/parser/v2/internal/threshold/threshold_test.go
new file mode 100644
index 0000000..1f82e2d
--- /dev/null
+++ b/parser/v2/internal/threshold/threshold_test.go
@@ -0,0 +1,64 @@
+package threshold
+
+import "testing"
+
+// TestPass — табличный тест порога R5 на min_reviews=50, min_rating=4.0:
+// обе границы включительные (ровно 50 отзывов и ровно 4.0 проходят).
+func TestPass(t *testing.T) {
+	const minReviews = 50
+	const minRating = 4.0
+
+	cases := []struct {
+		name     string
+		reviews  int
+		rating   float64
+		wantPass bool
+	}{
+		{"ровно на границе — проходит", 50, 4.0, true},
+		{"на один отзыв меньше порога — отсев", 49, 4.0, false},
+		{"рейтинг ниже порога — отсев", 50, 3.99, false},
+		{"запас по обоим — проходит", 100, 5.0, true},
+		{"нулевые значения — отсев", 0, 0, false},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			if got := Pass(c.reviews, c.rating, minReviews, minRating); got != c.wantPass {
+				t.Errorf("Pass(%d, %.2f) = %v, ожидалось %v",
+					c.reviews, c.rating, got, c.wantPass)
+			}
+		})
+	}
+}
+
+// TestRejectReason проверяет парность Pass/RejectReason: для проходящих —
+// пустая строка, для отсева — непустая причина по-русски.
+func TestRejectReason(t *testing.T) {
+	const minReviews = 50
+	const minRating = 4.0
+
+	cases := []struct {
+		name    string
+		reviews int
+		rating  float64
+		want    string // "" — причина должна быть пустой
+	}{
+		{"проходит — без причины", 50, 4.0, ""},
+		{"проходит с запасом — без причины", 100, 5.0, ""},
+		{"мало отзывов — причина", 49, 4.0, "непусто"},
+		{"низкий рейтинг — причина", 50, 3.99, "непусто"},
+		{"оба условия нарушены — причина", 0, 0, "непусто"},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			got := RejectReason(c.reviews, c.rating, minReviews, minRating)
+			if c.want == "" && got != "" {
+				t.Errorf("RejectReason(%d, %.2f) = %q, ожидалось пусто",
+					c.reviews, c.rating, got)
+			}
+			if c.want != "" && got == "" {
+				t.Errorf("RejectReason(%d, %.2f) пуст, ожидалась причина",
+					c.reviews, c.rating)
+			}
+		})
+	}
+}
diff --git a/parser/v2/internal/verify/verify.go b/parser/v2/internal/verify/verify.go
new file mode 100644
index 0000000..f33fc08
--- /dev/null
+++ b/parser/v2/internal/verify/verify.go
@@ -0,0 +1,57 @@
+// Package verify — verify-фаза v2 (V2-SPEC §11a): построители query/key для
+// site_checks. Пакет чистый: сети (DDG Lite, живость socials — Ф4) здесь нет,
+// как и записи кэша (это store).
+//
+// Правила §11a/R1:
+//
+//	query = "{name} {+7 XXX XXX-XX-XX}" — телефон sortedPhones[0] лида;
+//	без телефона query = "{name}";
+//	key   = hex(sha256(query)[:16]) — 32 hex-символа.
+package verify
+
+import (
+	"crypto/sha256"
+	"encoding/hex"
+	"sort"
+)
+
+// Query собирает query site_checks по §11a: имя + телефон в формате
+// "+7 XXX XXX-XX-XX". Телефон — лексикографический минимум списка
+// (sortedPhones[0]; R4 — перестановка телефонов не меняет query;
+// normalize не нужен — список уже в "7XXXXXXXXXX"). Без телефонов —
+// только имя.
+func Query(name string, phones []string) string {
+	if len(phones) == 0 {
+		return name
+	}
+	sorted := make([]string, len(phones))
+	copy(sorted, phones)
+	sort.Strings(sorted)
+	if formatted := FormatPhone(sorted[0]); formatted != "" {
+		return name + " " + formatted
+	}
+	// Телефон есть, но не в формате 7XXXXXXXXXX — некуда форматировать;
+	// не оставляем хвостовой пробел, query остаётся по имени.
+	return name
+}
+
+// FormatPhone форматирует "7XXXXXXXXXX" в "+7 XXX XXX-XX-XX" (эталон RECON §1:
+// «+7 843 291-10-16»). Всё, что не 11 цифр с ведущей «7», — пустая строка.
+func FormatPhone(p string) string {
+	if len(p) != 11 || p[0] != '7' {
+		return ""
+	}
+	for i := 0; i < len(p); i++ {
+		if p[i] < '0' || p[i] > '9' {
+			return ""
+		}
+	}
+	return "+7 " + p[1:4] + " " + p[4:7] + "-" + p[7:9] + "-" + p[9:11]
+}
+
+// Key — ключ кэша site_checks (R1): hex(sha256(s)[:16]) — 32 hex-символа
+// в нижнем регистре. Стабилен по построению.
+func Key(s string) string {
+	sum := sha256.Sum256([]byte(s))
+	return hex.EncodeToString(sum[:16])
+}
diff --git a/parser/v2/internal/verify/verify_test.go b/parser/v2/internal/verify/verify_test.go
new file mode 100644
index 0000000..7595232
--- /dev/null
+++ b/parser/v2/internal/verify/verify_test.go
@@ -0,0 +1,103 @@
+package verify
+
+import (
+	"regexp"
+	"strings"
+	"testing"
+)
+
+// Эталонные строки — RECON §1 (site_checks.query) / V2-SPEC §11a, вшиты
+// в тест независимо от реализации; эталонная БД v1 не читается.
+
+// TestQuery — формат query `"{name} {+7 XXX XXX-XX-XX}"`: телефон —
+// лексикографический минимум списка (sortedPhones[0], R4/§11a), формат
+// FormatPhone; без телефона — только имя.
+func TestQuery(t *testing.T) {
+	cases := []struct {
+		name   string
+		title  string
+		phones []string
+		want   string
+	}{
+		{"эталон RECON §1", "Межрегиональный клинико-диагностический центр",
+			[]string{"78432911016", "78432911023", "78432911024"},
+			"Межрегиональный клинико-диагностический центр +7 843 291-10-16"},
+		{"перестановка телефонов не меняет минимум (R4)", "X",
+			[]string{"78432911024", "78432911016", "78432911023"},
+			"X +7 843 291-10-16"},
+		{"один телефон", "Salon", []string{"78432111111"}, "Salon +7 843 211-11-11"},
+		{"без телефона — только имя", "X", nil, "X"},
+		{"пустой список — только имя", "X", []string{}, "X"},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			if got := Query(c.title, c.phones); got != c.want {
+				t.Errorf("Query(%q, %v) = %q, ожидалось %q", c.title, c.phones, got, c.want)
+			}
+		})
+	}
+}
+
+// TestFormatPhone — формат "7XXXXXXXXXX" → "+7 XXX XXX-XX-XX"; всё, что не
+// 11 цифр с ведущей «7», даёт пустую строку.
+func TestFormatPhone(t *testing.T) {
+	cases := []struct {
+		name string
+		in   string
+		want string
+	}{
+		{"эталон брифа", "78432911016", "+7 843 291-10-16"},
+		{"буквы — пусто", "abc", ""},
+		{"10 цифр — пусто", "7843291101", ""},
+		{"12 цифр — пусто", "784329110161", ""},
+		{"восьмёрка — пусто", "88432911016", ""},
+		{"пустая строка — пусто", "", ""},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			if got := FormatPhone(c.in); got != c.want {
+				t.Errorf("FormatPhone(%q) = %q, ожидалось %q", c.in, got, c.want)
+			}
+		})
+	}
+}
+
+// Тестовые векторы SHA-256 (RFC 6234 / FIPS 180): etalon — hex(sha256(s)[:16]),
+// 32 hex-символа (R1). Значения вычислены независимо от реализации.
+var keyVectors = []struct {
+	in   string
+	want string
+}{
+	{"", "e3b0c44298fc1c149afbf4c8996fb924"},
+	{"a", "ca978112ca1bbdcafac231b39a23dc4d"},
+}
+
+// TestKey — длина 32 hex-символа, совпадение с векторами SHA-256,
+// стабильность (повторный вызов — тот же результат).
+func TestKey(t *testing.T) {
+	hexRe := regexp.MustCompile(`^[0-9a-f]{32}$`)
+	for _, v := range keyVectors {
+		got := Key(v.in)
+		if got != v.want {
+			t.Errorf("Key(%q) = %q, ожидалось %q", v.in, got, v.want)
+		}
+		if !hexRe.MatchString(got) {
+			t.Errorf("Key(%q) = %q — не 32 hex-символа", v.in, got)
+		}
+		if again := Key(v.in); again != got {
+			t.Errorf("Key(%q) нестабилен: %q и %q", v.in, got, again)
+		}
+	}
+	// Разные входы дают разные ключи.
+	if Key("") == Key("a") {
+		t.Error("Key(\"\") == Key(\"a\") — коллизия на разных входах")
+	}
+	// Кириллица тоже даёт 32 hex-символа.
+	if got := Key("Межрегиональный клинико-диагностический центр +7 843 291-10-16"); len(got) != 32 || !hexRe.MatchString(got) {
+		t.Errorf("Key(кириллица) = %q — не 32 hex-символа", got)
+	}
+	// Hex в нижнем регистре.
+	if got := Key("x"); got != strings.ToLower(got) {
+		t.Errorf("Key не в нижнем регистре hex: %q", got)
+	}
+}
diff --git a/parser/v2/main.go b/parser/v2/main.go
new file mode 100644
index 0000000..6e9e279
--- /dev/null
+++ b/parser/v2/main.go
@@ -0,0 +1,12 @@
+// parser-v2 — парсер лидов v2 (каркас Ф2).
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

