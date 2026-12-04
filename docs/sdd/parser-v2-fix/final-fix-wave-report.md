# Отчёт: финальная fix-волна Ф2 (после whole-branch ревью) — I1–I4, M2, M4

СТАТУС: done (все 7 находок выполнены)

СДЕЛАНО:
Все находки одним согласованным проходом: минимальный фикс + покрывающий тест на каждый пункт (TDD: тесты добавлены вместе с фиксом, focused-прогоны по пакетам после каждого фикса). `go mod tidy` не гонялся, go.mod/go.sum не менялись, эталоны (parser/data, parser/scraper, parser/config.yaml, parser/postproc, score.yaml) не тронуты. Сеть/БД в тестах не используются (только t.TempDir()).

ФАЙЛЫ:
- parser/v2/internal/normalize/normalize.go, normalize_test.go (I1)
- parser/v2/internal/dedup/dedup_test.go (I1, тест через EntityKey; dedup.go — делегирует normalize.Fingerprint, правка не требовалась)
- parser/v2/internal/verify/verify.go, verify_test.go (I2)
- parser/v2/internal/store/store.go, store_test.go (I3, I4)
- parser/v2/internal/threshold/threshold.go, threshold_test.go (M2)
- parser/v2/internal/config/config.go, config_test.go (M4)
- docs/superpowers/plans/2026-12-01-parser-v2-skeleton.md (M1, правка плана — отдельный коммит)

СОДЕРЖАНИЕ ПО НАХОДКАМ:

I1 — normalize.Fingerprint не понимал элемент «tel1, tel2»:
- Фикс: внутри Fingerprint список телефонов склеивается запятой и разбирается `Phones(strings.Join(phones, ","))` (§4: phones := normalize.Phones(org.phones)) — элемент вида «79297614777, 79033052390» корректно разбивается; минимум берётся по нормализованным номерам (R4), остальное без изменений (FingerprintV1).
- Тест TestFingerprintCommaElement: один элемент `"79297614777, 79033052390"` == два раздельных элемента; перестановка внутри элемента (R4) тоже тот же ключ.
- R4-векторы существующих тестов НЕ изменились (TestFingerprintR4 «306ef52c…», TestFingerprintR4MixedFormats, TestFingerprintV1, TestFingerprintDegenerate — все зелёные без правок).
- dedup согласован: тест TestEntityKeyCommaElement через EntityKey (делегирование normalize.Fingerprint, отдельной правки не потребовалось).

I2 — verify.Query сортировал сырые строки:
- Фикс: `list := normalize.Phones(strings.Join(phones, ","))` → пусто → `{name}`; иначе `sort.Strings(list)` → `FormatPhone(list[0])`. Если первым был бы `""` или `"+7 (843) 291-10-16"`, FormatPhone давал `""` и валидный телефон терялся — теперь список сначала нормализуется (§4), потом сортируется.
- Тесты: TestQuery дополнен кейсами: `["", "+7 (843) 291-10-16", "78432911023"]` → `X +7 843 291-10-16`; `["88432911023", "+7 (843) 291-10-16"]` → тот же минимум; `["", "abc"]` → только имя.
- Эталонный МКДЦ-кейс RECON §1 остался зелёным без правок; guard против хвостового пробела сохранён (после Phones ветка недостижима — задокументировано).

I3 — busy_timeout разовым db.Exec действовал на одно соединение пула:
- Фикс: выбран DSN-вариант (пайплайн Ф3–Ф6 пишет параллельно, MaxOpenConns(1) неприемлем): `sql.Open("sqlite", dsn(path))`, где dsn добавляет `_pragma=busy_timeout(5000)` — modernc.org/sqlite применяет параметр к каждому соединению пула; разовый `PRAGMA busy_timeout = 5000` убран. dsn() корректно выбирает `?`/`&`, если путь уже содержит query.
- Тест TestOpenBusyTimeoutPerConnection: через Open два разных соединения пула (db.Conn держит первое до Close, поэтому второе — заведомо другое соединение) — оба видят `PRAGMA busy_timeout` = 5000.

I4 — R10/R11 не enforced в UpsertOrg/UpsertLead:
- Фикс: в INSERT (и, транзитивно, DO UPDATE через excluded.*) пишутся литералы: orgs.district всегда `''` (R10), leads.district всегда `''` (R10), leads.sent_to_tg всегда `0` (R11). Поля District/SentToTg структур игнорируются при записи, в структурах оставлены для чтения. Задокументировано в док-комментариях upsert-ов.
- Тест TestUpsertWritesDistrictAndSentToTgLiterals: продюсер передал `District: "Вахитовский"`, `SentToTg: true` → в БД `''` и `0`.

M2 — RejectReason не выдавал причину при NaN:
- Фикс: причина строится от `!Pass(...)` (early return ""), кейс рейтинга сделан явным: `math.IsNaN(rating) || rating < minRating` (NaN не проходит ни одно сравнение >=, Pass=false, но сырая `rating < minRating` была бы false и причина осталась бы пустой).
- Тест TestRejectReasonNaN: `Pass(100, NaN) == false` И `RejectReason(100, NaN) != ""`.

M4 — config.resolvePath зависел от CWD:
- Фикс: результат `filepath.Join(base, p)` приводится через `filepath.Abs` к абсолютному виду (при ошибке Abs — откат к joined); пустое и абсолютное значения возвращаются как есть.
- Тесты: TestLoadV2Config ассерты поправлены на ожидание абсолютных путей (база через filepath.Abs; семантика не менялась — те же каталоги); добавлен TestResolvePathCWDIndependent (относительная база → абсолютный результат; "" и абсолютный путь — как есть).

M1 — правка ПЛАНА (документация, не код):
- docs/superpowers/plans/2026-12-01-parser-v2-skeleton.md: в Review Focus (строка 26) и в шагах Task 3 (строка 104) опечатка фикстуры `Phone("7903305239")→"79033052390"` заменена на пару по RECON §2: `Phone("7903305239")→"77903305239"` (10 цифр → «7»+номер) и `Phone("9033052390")→"79033052390"` — как закреплено в фактическом normalize_test.go; добавлено пояснение, что это опечатка брифа, чтобы будущие сессии не «починили» корректный код.

ПРОВЕРКА:
- Focused-прогоны после каждого фикса: normalize, dedup, verify, store, threshold, config — все ok.
- Финал (свежий `-count=1`): `go test ./...` → ok по всем 13 пакетам (cli, config, dedup, export, match, normalize, score, solvency, sources/twogis, sources/yandex, store, threshold, verify; корень модуля — без тестов). Ни одного FAIL (проверено по `-v`: 188 строк RUN/ok, FAIL-строк нет); всего тестов > 77 (188 = количество top-level + subtests запусков).
- `go vet ./...` → чисто (без вывода).
- `gofmt -l .` (в parser/v2) → пусто (после gofmt -w store.go/store_test.go).

НЕ УДАЛОСЬ: —

РИСКИ:
- I3: DSN-параметр `_pragma=busy_timeout(5000)` покрывает каждое соединение пула, но при блокировке дольше 5 с писатель всё ещё получит ошибку busy — семантика прежняя, изменился только охват соединений. Если Ф3–Ф6 потребуют другого таймаута — менять константу в dsn().
- I2: verify теперь импортирует normalize — пакет перестал быть «нулевым» по локальным зависимостям (цикла нет: normalize ни от кого не зависит). Формат-строки verify.FormatPhone остались строгими (ровно 11 цифр с «7»), мусор в списке выбрасывается на этапе Phones, а не форматировщика.
- M4: пути в конфиге стали абсолютными — если какой-то внешний потребитель (логи/экспорт) сравнивал их со строкой из config.yaml, сравнение сломается; внутри v2 пути используются только как пути, конфликтов не найдено.
- I4: литералы R10/R11 пишутся при записи; поля структур игнорируются продюсером — если позже появится легитимный источник района/флага TG-отправки, в upsert-ы придётся вернуть параметры, а не поля структур молча.

Коммиты (локально, без push):
- 30b468c fix(v2): финальная волна ревью Ф2 (I1-I4, M2, M4)
- 0c09f41 docs(v2): план Ф2 — исправлена опечатка фикстуры Phone (RECON §2)
