# Отчёт: фикс-волна финального ревью Ф3 (парсер v2)

Дата: 2026-12-02. Статус: DONE. Коммиты в локальный main (push не выполнялся).
Верификация: `go test -count=1 ./...` — все пакеты ok, ноль FAIL; `go vet ./...` — чисто;
`gofmt -l .` (в каталоге `parser/v2`) — пусто (в go1.27.4 `go fmt -l` не поддерживает флаг,
использовался бинарник `%LOCALAPPDATA%\Programs\go\bin\gofmt.exe`).
Границы: `net/http` в `parser/v2/internal/sources` не импортируется (только упоминания в
док-комментариях о его отсутствии); эталоны (`parser/data/`) не тронуты. TDD не применялся
(GREEN-first, допустим для точечных фиксов по брифу); все новые тест-кейсы прошли.

## A. config — NaN и whitespace-only в validate

Файлы: `parser/v2/internal/config/config.go`, `parser/v2/internal/config/config_test.go`.

1. **NaN.** Диапазонные проверки заменены на форму с отрицанием, отсекающую NaN:
   - `filters.min_rating`: было `c.Filters.MinRating < 0 || c.Filters.MinRating > 5`,
     стало `!(c.Filters.MinRating >= 0 && c.Filters.MinRating <= 5)`.
   - `matching.name_threshold`: было `<= 0 || > 1`,
     стало `!(c.Matching.NameThreshold > 0 && c.Matching.NameThreshold <= 1)`.
2. **Whitespace-only.** Цикл обязательных строковых полей (city, city_slug,
   yandex_region, user_agent, score_path, storage.db, storage.export_dir):
   `if f.value == ""` → `if strings.TrimSpace(f.value) == ""` (добавлен импорт `strings`).
3. **Комментарий** validate (было «Пустая точка (0,0)-стиля здесь не валидация…»)
   переформулирован без «(0,0)-стиля»: отсутствие значения — это нулевые значения Go
   (пустая и пробельная строка, пустой список), а не нулевые координаты (0,0) из M6;
   плюс пояснение, почему диапазоны проверяются через отрицание (NaN).

Тесты (`TestLoadValidationErrors`, табличные): добавлены
`{"min_rating: .nan", …, "config: filters.min_rating:"}`,
`{"name_threshold: .nan", …, "config: matching.name_threshold:"}`,
`{"city: пробелы", …, "config: city:"}` (`city: "   "`).
Прогон: `go test -count=1 -run 'TestLoadValidationErrors/(min_rating|name_threshold|city)' -v ./internal/config/`
— все 8 кейсов PASS (yaml.v3 парсит `.nan` в NaN; старая форма проверки NaN пропускала бы).

Коммит: `5a1549d fix(v2): config — NaN и whitespace в validate (финальное ревью Ф3)`.

## B. yandex — анти-бот: регистронезависимые маркеры (R-ф1)

Файлы: `parser/v2/internal/sources/yandex/parse.go`, `parse_test.go`.

1. `blocked(pageHTML)`: страница приводится к нижнему регистру **один раз до цикла**
   (`lower := strings.ToLower(pageHTML)`), затем каждый маркер сравнивается
   `strings.Contains(lower, strings.ToLower(m))`. Один хелпер вызывается и в
   `ParseList`, и в `ParseDetail` — оба покрытия одной правкой. Док-комментарии
   `blocked`/`blockedMarkers` дополнены мотивировкой R-ф1: регистр живой капчи
   неизвестен, контракт ErrBlocked (не дать Ф4 молча потерять прогон) приоритетнее
   точного совпадения — выбор v2.
2. **Табличный тест** `TestParseBlockedMarkers`: 4 кейса — три маркера
   (`unusual traffic`, `are you a robot`, `подтвердите, что вы не робот`) и заглавная
   форма `Are you a robot?`; каждый прогон проверяет и `ParseList` (ErrBlocked +
   пустой список), и `ParseDetail` (ErrBlocked + нулевой Detail), через `errors.Is`.
   Прогон: `go test -count=1 -run TestParseBlockedMarkers -v ./internal/sources/yandex/`
   — 4/4 PASS. Существующие `TestParseListBlocked`/`TestParseDetailBlocked` (фикстуры
   list_blocked.html / detail_blocked.html) не тронуты, по-прежнему зелёные.

## C. twogis — дубли rating/reviews/branch не в имя (R-ф2)

Файлы: `parser/v2/internal/sources/twogis/parse.go`, `parse_test.go`.

1. `linkItem`: условия кейсов switch больше не привязаны к `!…Set` — матч regexp'а
   проверяется всегда; в уже-set ветке значение не перезаписывается, узел в любом
   случае отбрасывается `continue` (не проваливается в nameParts). Поведение при
   первом совпадении не изменилось; ParseFloat/Atoi-ошибки по-прежнему не валидны
   как значение, но узел всё равно не попадает в имя (соответствует ruling R-ф2:
   любой узел, матчащий rating-/reviews-/branch-регэксп, исключается из имени).
   Док-комментарий linkItem обновлён (упоминание R-ф2 и сценария «Шоколад 4,8»).
2. **Тест** `TestParseListDuplicateRating`: ссылка с дублем rating-узла
   (`<span>Шоколад</span><span>4,8</span><span>4,8</span>`) → `Rating = 4.8`
   (один раз, дубль не переопределяет), `Name = "Шоколад"` без «4,8», len(items)=1.
   Прогон: `go test -count=1 -run TestParseList -v ./internal/sources/twogis/`
   — 5/5 PASS (включая существующие кейсы).

## D. store — пин updated_at в TestFailJob

Файл: `parser/v2/internal/store/jobs_test.go`.

В `TestFailJob` перед `s.FailJob(...)` добавлены пин и вызов хелпера (как в
TestClaimAndFinishJob / TestResetRunningJobs):

```go
const fake = "2000-01-01T00:00:00Z"
setUpdatedAt(t, s, job2.ID, fake)
```

с комментарием, что без пина ассерт `ts.After(2000-01-01)` истинен и без записи
updated_at в FailJob (vacuous-ассерт). Прогон:
`go test -count=1 -run TestFailJob -v ./internal/store/` — PASS. Fix-комментарий
внутри теста («FailJob переписывает updated_at…») сохранён ниже по коду.

## E. PARITY.md — формулировки + строка о регистре (R-ф3)

Файл: `docs/PARITY.md`.

1. **Similarity (раздел 1).** «Влияет на методы coords+name, name+near и на пороги
   weakname» → «Влияет на методы coords+name и name+near (ветки Similarity-порога);
   weakname в v2 — это sharesBrandKey, Similarity там не участвует».
2. **brandKeys (раздел 3).** «семантика v1 (Contains) неизвестна» → «точная семантика
   слабого сравнения имён в v1 неизвестна — Contains была реализацией Ф2-v2, в Ф3
   заменена сравнением по целым словам («spa» больше не матчит «spaghetti»)».
3. **-rubric (раздел 7).** Переформулирован как совпадение с семантикой v1, а не
   расхождение: «v1-флаг тоже был повторяемым и запятую не сплитил; запись — для
   полноты реестра, расхождения с v1 нет».
4. **НОВЫЙ пункт в раздел 6** (по R-ф1): «Анти-бот маркеры Яндекса сравниваются
   регистронезависимо (ToLower)» — суть → причина (выбор v2: регистр маркеров в
   живых капчах неизвестен, контракт ErrBlocked — не дать Ф4 молча потерять прогон —
   приоритетнее точного совпадения; страница приводится к нижнему регистру один раз
   до цикла маркеров) → зафиксировано (ruling R-ф1, Ф3) → закрывается Ф7. Формат
   пункта — как у остальных (суть жирным → причина → Зафиксировано → Закрывается).

## Коммиты

| SHA | Subject |
|---|---|
| `5a1549d` | fix(v2): config — NaN и whitespace в validate (финальное ревью Ф3) |
| `7d14660` | fix(v2): анти-бот регистр+табличный тест; twogis дубли не в имя |
| `69737f7` | fix(v2): jobs_test пин updated_at; PARITY формулировки+регистр |

3 коммита, все атомарные (A; B+C; D+E), в локальный main, push не выполнялся.

## Финальная верификация

- `go test -count=1 ./...` (workdir `parser/v2`): все 14 пакетов с тестами `ok`
  (config, dedup, export, match, normalize, score, solvency, cardjson, dom, twogis,
  yandex, store, threshold, verify, cli), ноль FAIL.
- `go vet ./...`: без вывода (чисто).
- `gofmt -l .`: пусто.
- Границы: grep `net/http` в `parser/v2/internal/sources` — только док-комментарии;
  `git status` — эталоны и прочие файлы не изменены; рабочее дерево чисто
  (кроме untracked `.superpowers/`, вне скоупа волны).

## Концерны

Нет блокирующих. Отметка на Ф7: регистронезависимое сравнение маркеров расширяет
мату ErrBlocked (может сработать на тексте капчи в произвольном регистре в контенте
товарной страницы — практически маловероятно, принято ruling'ом R-ф1 сознательно).
