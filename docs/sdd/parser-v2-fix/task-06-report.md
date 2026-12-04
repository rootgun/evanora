# Task 6 — solvency: формула §6, why, tier — отчёт

## СТАТУС

done

## СДЕЛАНО

Создан пакет `parser/v2/internal/solvency` — единственная точка расчёта solvency по V2-SPEC §6: `Compute(Input, *score.Spec, now) Result{Value, Tier, Why, Max}`. Формула Σ(признак × вес) × множитель × scale строго из score.yaml (веса через `sp.Weight`, множитель/scale/пороги через поля Spec — ничего не захардкожено), без клэмпа и нормализации. Признаки: reviews (log10(n)/2.5, потолок 1.0), rating ((r−3.5)/1.5 без клэмпа), freshness (≤30/≤90/≤180 дней → 1.0/0.6/0.3, nil → 0 + объяснение), niche (из sp.Niches, нет значения → 0 + «ниша «X» отсутствует в score.yaml — 0»), size (1=0.3, 2–3=0.6, ≥4=1.0, nil → 0 + объяснение), reachability (тел+месс=1.0, один=0.6, нет=0), socials (R12: ≥1 живая → 1.0; все проверенные мёртвые → 0.4; нет ссылок → 0; проверены не все → 0 + предупреждение с числами). Множитель no_own_site по R9 (строго SiteYandex=false && Site2gis=false). Max по R13 = scale × множитель × Σвесов из файла. Tier по R2: A ≥ sp.Work, B [sp.Queue, sp.Work), C < sp.Queue, без телефона всегда C. Why — части через « · » в порядке §6 с финалом «solvency X/Y».

## ФАЙЛЫ

- Создано: `parser/v2/internal/solvency/solvency.go`
- Создано: `parser/v2/internal/solvency/solvency_test.go`

## ПРОВЕРКА

TDD: сначала тест-таблица (fixture 61.8/115, границы тира, freshness, socials, потолок отзывов, ниша из файла, множитель/Max, size, reachability), прогон — RED (компиляция: undefined: Input/Compute/tier), затем реализация — GREEN с первого прогона.

- `go test ./internal/solvency/` → `ok evanora/parser/v2/internal/solvency` (10 тестов, 27 субтестов, все PASS; fixture: Value 61.8±0.05, Max 115, Tier A, Why содержит «solvency 61.8/115»).
- `go test -count=1 ./...` (модуль parser/v2) → все 7 пакетов ok (cli, config, dedup, normalize, score, solvency, threshold).
- `go vet ./...` → чисто, без вывода.
- `gofmt -l .` → пусто (после одного прохода gofmt -w по тесту: выравнивание struct-литералов).

## НЕ УДАЛОСЬ

— (в рамках задачи препятствий не было; `go mod tidy` не гонялся по требованию, новых зависимостей нет — только stdlib + `internal/score`).

## РИСКИ

- `Result.Value` хранится как есть (без округления) — отображаемое «61.8» даёт `%.1f`; сравнение с порогами идёт по сырому значению. Если на этапе leads/экспорта понадобится согласованность хранимого и отображаемого значения — округление нужно добавить на уровне вызывающего кода (в §6 оно не специфицировано).
- `Why` ниши с пустым Niche рендерится как «ниша «» отсутствует в score.yaml — 0» (дословная формулировка брифа с подстановкой X); если захотят «ниша не указана» — правка в одном месте.
- Будущая дата LastReviewAt трактуется как «свежая» (hours ≤ 720 → 1.0) — границы по часам, отрицательные значения уходят в первую ветку.

## Коммиты

- `2822e35` feat(v2): solvency — формула score.yaml, why, tier (R2/R9/R12/R13)
