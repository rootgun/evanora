# Fix wave — Ф4 (сетевой слой) парсера v2, после финального ревью ветки

Одна волна, полный список находок финального ревью. Дата: 2026-12-02.
Коммит: `fix(v2): Ф4 — отмена ctx не кэширует вердикт (I1), валидация verify.timeout_ms/delay_ms (I2), косметика финального ревью`.

## I1 (Important) — отмена ctx во время проверки кэшировала ложный вердикт и возвращала успех

**Что изменилось** (`parser/v2/internal/verify/runner.go`):

- `RunSiteChecks`: после `fetchDDG` и ДО `PutSiteCheck` добавлена проверка
  `ctx.Err() != nil` → `return st, err` (сырая ошибка контекста — стиль
  пакета, как в проверке начала итерации и ошибках БД). Запись кэша не
  выполняется, ложный inconclusive не попадает в 30-дневный кэш.
- `RunSocials`: после `checkLink` и ДО `PutSocialCheck` — та же проверка
  `ctx.Err() != nil` → `return results, st, err`.
- Док-комментарии обеих функций дополнены: отмена ctx во время сетевой
  проверки прерывает обход без записи вердикта («кэшируется вердикт
  завершённой проверки, а не отмена»).
- Проверка в начале итерации сохранена: отмена до цикла — прежнее поведение
  (ранний выход без сети).

**Покрывающие тесты** (`parser/v2/internal/verify/runner_test.go`):

- `TestRunSiteChecksCtxCancelDuringLastCheck` — 2 лида; `cancel()` вызывается
  в хендлере тест-сервера при 2-й (последней) сетевой проверке.
  Утверждения: `errors.Is(err, context.Canceled)`; кэш отменённой проверки
  (query лида 2) — отсутствует (`store.SiteCheck`); кэш проверки, завершённой
  до отмены (лид 1), — присутствует со статусом found.
- `TestRunSocialsCtxCancelDuringLastCheck` — 2 лида × 2 ссылки; `cancel()` при
  4-й (последней) проверке. Утверждения: `errors.Is(err, context.Canceled)`;
  кэш `/site` — отсутствует (`store.SocialCheck`); кэш `/vk`, `/inst`, `/tg`
  — присутствует со статусом alive.
- Все существующие тесты пакета зелёные (в т.ч. на отмену до цикла —
  раннего теста на неё не было, ранний выход остаётся в коде).

## I2 (Important) — validate не проверял verify.timeout_ms / verify.delay_ms

**Что изменилось** (`parser/v2/internal/config/config.go`, `validate()`):

- `verify.delay_ms` добавлен в существующий цикл неотрицательных значений
  (рядом с rate.delay_ms/jitter_ms/retries и verify.max_per_run/cache_days).
- Новая проверка `verify.timeout_ms > 0` («config: verify.timeout_ms: значение
  должно быть больше 0») с комментарием: TimeoutMS ≤ 0 у http.Client — «без
  таймаута», а не нулевой (§11a: 12s).

**Покрывающие тесты** (`config_test.go`, `TestLoadValidationErrors` — стиль
таблицы сохранён, замены в `validConfigBody`):

- `{"verify delay_ms < 0", "delay_ms: 1000", "delay_ms: -1", "config: verify.delay_ms:"}`
- `{"verify timeout_ms: 0", "timeout_ms: 12000", "timeout_ms: 0", "config: verify.timeout_ms:"}`

## Minor косметика финального ревью

- **M2** (`parser/v2/internal/fetch/robots.go`) — только комментарий
  `robotsAllowed`: убрано завышение «загрузка одного хоста — один раз»;
  теперь «правила кэшируются на клиенте; при конкурентном первом доступе
  возможна повторная загрузка — мьютекс защищает только карту». Поведение
  не менялось.
- **M5.1** (`config_test.go`) — слипшийся док-комментарий
  `TestResolvePathCWDIndependent` (`…к абсолютному// виду…`) восстановлен в
  две чистые строки.
- **M5.2** (`runner_test.go`, `TestRunSiteChecksOrderAndPauses`) — комментарий
  исправлен под код («первому запросу — not_found, второму — found»);
  статусы привязаны к лидам: кэш query лида 1 → not_found, лида 2 → found.
- **M5.3** (`sitecheck_test.go`) — удалён лишний `_ = aggregatorFirst`.
- **M1+M3** (`docs/PARITY.md`, §8, без новых записей и перенумерации):
  - пункт 4 (robots): уточнено совпадение User-agent — без учёта регистра
    (`strings.EqualFold`), точное имя, не подстрока; добавлена фраза, что
    сбой загрузки robots (сеть/404/мусор, включая временный) кэширует
    allow-all на время жизни клиента (осознанный выбор v2);
  - пункт 7 (TTL): формулировка ужата под фактический короткий шонткат —
    `cache_days<=0` → `fresh` возвращает false без сравнения, кэш всегда
    несвежий; формат реестра (суть → причина → зафиксировано → закрывается)
    сохранён.

## Проверка

Все команды — из `C:\project-evanora\parser\v2`, Go через
`$env:LOCALAPPDATA\Programs\go\bin\go.exe`, тесты всегда `-count=1`:

| Команда | Результат |
|---|---|
| `go build ./...` | пусто (0 ошибок) |
| `go vet ./...` | пусто (0 ошибок) |
| `go test -count=1 ./...` | `ok` по всем пакетам, 0 FAIL (internal/cli, config, dedup, export, fetch, match, normalize, score, solvency, sources/*, store, threshold, verify; 2 пакета без тестов — корень и internal/sources) |
| `gofmt -l .` (из parser/v2) | пусто |

Из корня репозитория:

| Команда | Результат |
|---|---|
| `git grep "net/http" -- internal/cli internal/export` | пусто |
| `git diff --stat 74a1f38..HEAD -- parser/data parser/scraper parser/config.yaml parser/postproc` | пусто |

Примечание: `gofmt -l .` из КОРНЯ репозитория перечисляет 5 ранее
существовавших файлов parser/postproc (не трогались этой волной — запрет
репозитория; фиксация форматирования postproc вне скоупа волны). Из
parser/v2 (где гейт по заданию) — пусто.

## Самопроверка

- I1 в обеих фазах одинаков по форме: проверка ctx после сетевого вызова и
  строго до Put*-вызова; бюджет уже израсходован, но кэш и агрегаты не
  пишутся — частичные агрегаты (st) не возвращаются как успех, возвращается
  ошибка контекста.
- Pin-тесты проверяют кэш именно через хранилище (store.SiteCheck /
  store.SocialCheck), а не через внутренние поля раннера.
- Строки замен в таблице TestLoadValidationErrors уникальны внутри
  validConfigBody: `timeout_ms: 12000` — только verify; `delay_ms: 1000` —
  только verify (rate — `delay_ms: 100`).
- Запрещённые файлы (parser/data/, parser/scraper, parser/config.yaml,
  parser/postproc/, parser/v2/config.yaml) не тронуты — подтверждено
  git diff --stat выше.
- Ошибки в стиле пакета: сырые (`return st, err`), без обёрток — как
  существующие проверки ctx и БД.

## Риски / примечания

- В RunSocials при отмене в середине ссылки результат по лиду (results[i])
  не заполняется — функция возвращает ошибку, вызывающий обязан её
  обработать; частичные результаты не используются как успех.
- Поведение отмены в фазе site: если ctx отменён во время fetchDDG, бюджет
  расходуется (budget++ уже выполнен) — проверка считается «потраченной»
  попыткой прогона; это не влияет на идемпотентность (кэш не пишется,
  следующий прогон перепроверит).
