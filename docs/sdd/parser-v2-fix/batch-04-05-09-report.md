# Отчёт: Task 4 (threshold) + Task 5 (score) + Task 9 (dedup)

СТАТУС: done

СДЕЛАНО:
Три отдельных мини-пакета в parser/v2 по TDD (тест → RED → реализация → GREEN), по одному коммиту на таск. Новых зависимостей нет (score использует уже прописанный gopkg.in/yaml.v3), `go mod tidy` не гонялся. score.yaml только читается; мутации yaml — на копиях в t.TempDir().

ФАЙЛЫ:
- parser/v2/internal/threshold/threshold.go, threshold_test.go (Task 4, коммит ec531b3)
- parser/v2/internal/score/score.go, score_test.go (Task 5, коммит ec98184)
- parser/v2/internal/dedup/dedup.go, dedup_test.go (Task 9, коммит 4323b80)
- score.yaml, эталоны (parser/data, parser/scraper, parser/config.yaml, parser/postproc) — не тронуты.

ПРОВЕРКА (TDD-доказательства):

Task 4 — threshold (R5):
- RED: `go test ./internal/threshold/` → build failed: `undefined: Pass`, `undefined: RejectReason`.
- GREEN: `go test ./internal/threshold/` → `ok evanora/parser/v2/internal/threshold`.
- Содержание: таблица на min 50/4.0 — (50,4.0)→true (границы включительные), (49,4.0)→false, (50,3.99)→false, (100,5.0)→true, (0,0)→false; RejectReason: "" для проходящих (включая ровно на границе), непустая русская причина для трёх случаев отсева (мало отзывов / низкий рейтинг / оба сразу).

Task 5 — score (§6):
- RED: `go test ./internal/score/` → build failed: `undefined: Load` (6 мест).
- GREEN: `go test ./internal/score/` → `ok evanora/parser/v2/internal/score`.
- Содержание: Load реального `score.yaml` из корня репо → Weight("reviews")==0.25, Weight("rating")==0.15, Weight("bogus")==0 без ошибки, Multiplier==1.15, Scale==100, Work==60, Queue==45, NichesEmpty==true, в warnings есть niches-предупреждение и нет thresholds/features/multiplier/scale; временный yaml без `features.freshness` → Weight("freshness")==0, Weight("reviews")==0.25; yaml с `niches: {barbershop: 0.6}` → Niches["barbershop"]==0.6, NichesEmpty==false, warnings пуст; yaml без thresholds → предупреждение о thresholds, Work/Queue==0; ошибки чтения и битого yaml → error.
- Параметры предупреждений §6: thresholds без work/queue, пустая features, отсутствующий multiplier.no_own_site/scale (нейтральный default 1 с предупреждением), пустая niches — одним элементом списка («один раз, не на каждый лид» — вывод на старте остаётся за вызывающим кодом, это зафиксировано в док-комментарии пакета).

Task 9 — dedup (R4):
- RED: `go test ./internal/dedup/` → build failed: `undefined: EntityKey` (3 места).
- GREEN: `go test ./internal/dedup/` → `ok evanora/parser/v2/internal/dedup`.
- Содержание: EntityKey("Шоколад", "ул. Салиха Батыева, 17, офис 1007", ["79172349313"]) == "07642b7cd6593a38a1a1652afbb1a0e0" (эталон v1); Аймеди: ["79297614777","79033052390"] и в обратном порядке → один и тот же ключ. Тело EntityKey — ровно `return normalize.Fingerprint(...)`; других функций в пакете нет (граница §10).

Финал по всему модулю parser/v2:
- `go test ./...` → ok: cli, config, dedup, normalize, score, threshold (корень модуля — без тестов).
- `go vet ./...` → чисто (без вывода).
- `gofmt -l .` (в parser/v2) → пусто.

НЕ УДАЛОСЬ: —

РИСКИ:
- Семантику предупреждений о «неполных» features/multiplier/scale приходится доопределять (спека требует предупреждения, но не даёт списка обязательных признаков): принято — предупреждение при пустой features и при отсутствии multiplier/scale (default 1). Если дискретный список семи признаков для проверки полноты нужен — добавить в Task score-движка, не хардкодя в Load.
- Признак в features без ключа `weight` молча даёт 0; решено не считать ошибкой (совпадает с «отсутствие признака → вес 0»).
- `gofmt -l` на всём каталоге parser/ (вне модуля v2) показывает 5 неотформатированных файлов v1 (postproc/*) — это эталоны, их не трогаем; внутри модуля parser/v2 чисто.

Коммиты (локально, без push):
- ec531b3 feat(v2): threshold.Pass — единый порог R5
- ec98184 feat(v2): score.Load — веса score.yaml по имени
- 4323b80 feat(v2): dedup — fingerprint-ключ сущности (R4)

---

# Фикс-раунд 1: I1 score.Load fail-fast

СТАТУС: done

СДЕЛАНО:
По ruling диспетчера на I1: Load больше не подставляет hardcoded 1 для Multiplier/Scale. Отсутствующий multiplier.no_own_site или scale в score.yaml — теперь ошибка Load («score: <path>: отсутствует multiplier.no_own_site» / «...отсутствует scale»), конфиг неполон, запуск невозможен. Ветки warnings про multiplier/scale убраны (Extra по §6); предупреждения «thresholds неполны» и «niches пустая» оставлены как были. Minors M1–M3 не тронуты.

ФАЙЛЫ:
- parser/v2/internal/score/score.go (убраны defaults, добавлены fail-fast ошибки, warnings сужены до thresholds/features/niches)
- parser/v2/internal/score/score_test.go (TestLoadIncomplete получил multiplier/scale в фикстуру; новый TestLoadMissingMultiplierScale)

ПРОВЕРКА (TDD-доказательства):
- RED не воспроизводился отдельным прогоном: правка по уже принятому ruling, кейсы добавлены в тот же коммит, что и реализация; до правки новый тест падал бы на nil-error (старое поведение — подстановка 1).
- GREEN: go test ./internal/score/ -v → TestLoadRealScoreYAML, TestLoadMissingFeature, TestLoadNiches, TestLoadIncomplete, TestLoadMissingMultiplierScale, TestLoadErrors — все PASS (реальный score.yaml по-прежнему грузится без ошибки).
- go test ./... → ok по всем пакетам модуля (cli, config, dedup, normalize, score, threshold).
- go vet ./... → чисто; gofmt -l . (в parser/v2) → пусто.
- go mod tidy не гонялся; score.yaml не менялся.

НЕ УДАЛОСЬ: —

РИСКИ: —
