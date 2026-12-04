# Отчёт: батч Task 7 + Task 8 — verify: socials + Runner socials

Дата: 2026-12-02. Ветка: локальный main (C:\project-evanora), без push/worktree.

## Что реализовано

### Task 7 — `internal/verify/socials.go` (новый) + `socials_test.go` (новый)

- Константы статусов `social_checks`: `StatusAlive = "alive"`, `StatusDead = "dead"`, `StatusUnchecked = "unchecked"`.
- `classifySocial(status int, err error) string` — ЧИСТАЯ классификация строго R12 (подтверждено человеком):
  - `err != nil`: `errors.As` → `*net.DNSError` с `IsNotFound` (NXDOMAIN) → `dead`; любой другой сбой (таймаут, DNS без IsNotFound) → `unchecked`;
  - 2xx/3xx → `alive`; 404/410 → `dead`; всё прочее (403/429/400/401/5xx/1xx) → `unchecked`.
- `checkLink(ctx, client, rawURL) string` — ОДНА проверка без ретраев:
  - HEAD; при 405 → повтор GET тем же клиентом, ответ GET решает;
  - авто-редиректы отключены: `CheckRedirect → http.ErrUseLastResponse` ставится на КОПИИ клиента (`noFollow := *client`) — переданный клиент не мутируется, т.к. Runner делит его с site-фазой; 3xx считается живым по первому ответу (выбор v2 — PARITY);
  - таймаут — у переданного клиента (Verify.TimeoutMS); тела дренятся в `io.Discard` (соединение возвращается в пул);
  - классификация — `classifySocial` по финальному статусу/ошибке.
- `fresh` переиспользован из sitecheck.go (тот же TTL) — не дублировался.

### Task 8 — `internal/verify/runner.go` (расширен) + `runner_test.go` (расширен)

- `type SocialLeadResult struct { Live, Checked int }`, `type SocialStats struct { Alive, Dead, Unchecked, Cached int }`.
- `func (r *Runner) RunSocials(ctx, leads) ([]SocialLeadResult, SocialStats, error)`:
  - лиды по порядку входа (Ф6 передаёт отсортированными по id ASC), ссылки — в порядке массива `Socials`;
  - свежий кэш (`Store.SocialCheck` + `fresh`, тот же TTL) → `Cached++`, сети/бюджета/паузы нет; свежий вердикт кэша учитывается по лиду (см. «Решение» ниже);
  - бюджет — ОСТАТОК после `RunSiteChecks` (общий счётчик `Runner.budget`, новый код его не сбрасывает): исчерпан → `Unchecked++` БЕЗ записи в кэш, сети нет;
  - иначе `budget++`, пауза `DelayMS` (инъекция `r.Sleep`) только перед СЕТЕВОЙ проверкой, `checkLink`, `PutSocialCheck` — включая unchecked (unchecked кэшируется с тем же TTL, R12);
  - по лидам: alive → Live++ и Checked++; dead → Checked++; unchecked — ни туда, ни туда (checked = alive+dead);
  - `Enabled=false` → все ссылки Unchecked, по-лидовые результаты нулевые, кэш не читается и не пишется, сети нет, пауз нет, budget не трогается;
  - ошибка БД (чтение/запись) или контекста прерывает обход, возвращается частичный результат + ошибка;
  - guards `Now/Sleep/HTTP == nil` — как в `RunSiteChecks`.
- Одна функция, без agg-only дубля (YAGNI по брифу).

## Решение по неоднозначности брифа (докладываю диспетчеру)

Бриф фиксирует кэш-хит как «Cached, сети нет», но не уточняет влияние кэш-хита на по-лидовые Live/Checked и агрегаты. Принято:
- **По лиду**: свежий кэшированный вердикт учитывается (alive → Live+Checked; dead → Checked; unchecked — нет). Обоснование: Ф6 пишет `leads.socials_live/socials_checked` — состояние ссылок лида; иначе закэшированный alive молча выпадал бы из `socials_live` при повторном прогоне.
- **Агрегаты**: `Alive/Dead/Unchecked` — только сетевые проверки, `Cached` — отдельный счётчик (без двойного счёта), по аналогии с `SiteStats` (Found/NotFound/Inconclusive/Skipped/Cached).
Это решение отражено в тесте `TestRunSocialsCacheHitFree` (per-lead {2,2}/{2,2}, агрегаты `{Alive:3, Cached:1}`) и в комментарии в runner.go.

## TDD evidence

### Task 7
- RED: после написания `socials_test.go` — `go test -count=1 ./internal/verify/` → `[build failed] undefined: StatusAlive / classifySocial / checkLink` (10+ ошибок компиляции).
- GREEN: после реализации `socials.go` — `ok evanora/parser/v2/internal/verify 0.744s`; `go vet ./internal/verify/` — чисто.
- Коммит: `f88f601 feat(v2): verify — socials: HEAD/405→GET, alive/dead/unchecked строго R12`.

### Task 8
- RED: после добавления тестов в `runner_test.go` — `r.RunSocials undefined / undefined: SocialLeadResult / undefined: SocialStats` (9 ошибок компиляции).
- Промежуточный прогон выявил 2 падения (см. ниже «Итерация»), после правок — GREEN.
- Коммит: `ae7801a feat(v2): verify — Runner socials: общий бюджет/порядок/live+checked (R12)`.

### Итерация (внутри Task 8, между RED и GREEN)
1. Хелпер `newSocialsRunner` не задавал `r.Now` → кэш писался с реальным `time.Now`; исправлено (`r.Now = func() time.Time { return runNow }`).
2. Кэш-хит не учитывался по лиду → см. «Решение»; в реализацию добавлен `switch c.Status` в кэш-ветке, ожидания теста скорректированы на `{Alive:3, Cached:1}`.

## Тесты и результаты

Финальная проверка перед коммитами (все команды из `parser/v2`, Go полным путём `$env:LOCALAPPDATA\Programs\go\bin\go.exe`):

```
go test -count=1 ./...            → все 17 пакетов ok (включая internal/verify 1.119s)
go vet ./...                      → чисто (без вывода)
gofmt -l .                        → пусто
```

Фокус-прогон `-run 'RunSocials|ClassifySocial|CheckLink|RunSiteChecks' -v`: 15 тестов PASS, включая:

| Тест | Что покрывает |
|---|---|
| TestClassifySocial (9 кейсов) | таблица R12: 200/301/404/410/403/429/NXDOMAIN/DNS-без-IsNotFound/timeout |
| TestCheckLinkHead200Alive | HEAD, ровно один запрос, без ретраев |
| TestCheckLink405FallsBackToGET (2 кейса) | 405→GET тем же клиентом, ответ GET решает (200→alive, 404→dead) |
| TestCheckLinkRedirectNotFollowed | 301 без follow → alive, на /target запроса нет |
| TestCheckLinkTimeoutUnchecked | реальный таймаут (сервер 300ms, TimeoutMS 100) → unchecked — единственный разрешённый таймер |
| TestRunSocialsResultsOrderPauses | per-lead [2,2]/[1,2], Alive=3/Dead=1, порядок HEAD /vk→/inst→/tg→/site, budget=4, 4 паузы ×250ms, кэш 4 записи с CheckedAt=runNow |
| TestRunSocialsBudgetSharedWithSitePhase | site-фаза израсходовала MaxPerRun=2 → все 4 ссылки Unchecked, 0 сети, кэш не писан, 0 пауз |
| TestRunSocialsBudgetExhaustedMidway | MaxPerRun=3 без site-фазы → 3 проверены, 4-я Unchecked без записи кэша |
| TestRunSocialsCacheHitFree | свежая alive-запись → Cached, сети/бюджета/паузы нет по ней, 3 сетевых запроса |
| TestRunSocialsDisabled | Enabled=false → Unchecked=4, Cached=0 несмотря на свежий кэш, 0 сети/пауз, per-lead нули |

Внешней сети нет: только `httptest.Server`; URL сервера = rawURL напрямую (без rewrite-транспорта — он не нужен для socials, в комбинированном тесте бюджет+site-фаза `r.HTTP` подменён на прямой клиент после site-фазы).

## Изменённые файлы

- `parser/v2/internal/verify/socials.go` — новый (88 строк).
- `parser/v2/internal/verify/socials_test.go` — новый (144 строки).
- `parser/v2/internal/verify/runner.go` — +119 строк (типы, RunSocials, totalSocialLinks).
- `parser/v2/internal/verify/runner_test.go` — +297 строк (5 тестов + хелперы socialServer/socialsTwoLeads/newSocialsRunner/seedSocialCache).

Не тронуто: `parser/data/`, `parser/scraper`, `parser/config.yaml`, `parser/postproc/`, `parser/v2/config.yaml`. Новых зависимостей нет.

## Self-review

- Бюджет действительно общий: RunSocials читает/пишет тот же `Runner.budget`, не сбрасывает и не имеет отдельного счётчика; тест `TestRunSocialsBudgetSharedWithSitePhase` подтверждает (budget=2 до и после socials).
- Порядок: кэш → бюджет → пауза → сеть → кэш-запись; кэш-хит и бюджет-исчерпание не тратят пауз и сети.
- `noFollow := *client` — копия клиента, переданный не мутируется; таймаут и транспорт копии сохраняются.
- Тела ответов дренятся (`io.Copy(io.Discard, …)`) — соединения возвращаются в пул.
- `checkLink` повторяет GET только при `err == nil && status == 405`; ошибки сети идут в `classifySocial` как есть.
- Ошибки БД прерывают обход с частичным результатом — паттерн как в RunSiteChecks.
- gofmt/vet чисто; комментарии — русский, идентификаторы — английские.

## Концерны / риски

1. **Дизайн-решение по кэш-хитам** (см. «Решение») принято мной, бриф его не фиксировал: по-лидовые Live/Checked учитывают свежие кэшированные вердикты, агрегаты Alive/Dead — только сеть. Если Ф6/диспетчер expects иное — точка изменения одна: `switch c.Status` в кэш-ветке RunSocials (runner.go) + ожидания TestRunSocialsCacheHitFree.
2. Единственный реальный таймер — `TestCheckLinkTimeoutUnchecked` (~0.3s, сервер sleep 300ms при TimeoutMS 100ms); план это разрешает явно. На перегруженной машине flaky-риск минимален (порог 100ms vs 300ms).
3. `RunSocials` проверяет `ctx.Err()` на каждой ссылке (чуть чаще, чем per-lead в RunSiteChecks) — поведение не специфицировано брифом, выбрано более отзывчивое.

## Коммиты

- `f88f601` feat(v2): verify — socials: HEAD/405→GET, alive/dead/unchecked строго R12
- `ae7801a` feat(v2): verify — Runner socials: общий бюджет/порядок/live+checked (R12)
