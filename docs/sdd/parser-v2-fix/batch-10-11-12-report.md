# Отчёт: Task 10 (sources URL) + Task 11 (verify builders) + Task 12 (export контракты)

СТАТУС: done

СДЕЛАНО:
Три отдельных мини-пакета в parser/v2 по TDD (тест → RED → реализация → GREEN), по одному локальному коммиту на таск, без push. Всё — чистые билдеры/константы: ни сети, ни парсинга HTML, ни генерации файлов (Ф3/Ф4/Ф5 не создавались). Новых зависимостей нет (net/url, strconv, crypto/sha256, encoding/hex, encoding/json, sort — stdlib), `go mod tidy` не гонялся, go.mod/go.sum не менялись. store.Lead сверён с фактическим кодом internal/store (используется только в doc-комментарии export, импорта нет).

ФАЙЛЫ:
- parser/v2/internal/sources/yandex/yandex.go, yandex_test.go (Task 10, коммит efc9b75)
- parser/v2/internal/sources/twogis/twogis.go, twogis_test.go (Task 10, тот же коммит)
- parser/v2/internal/verify/verify.go, verify_test.go (Task 11, коммит b0b340e)
- parser/v2/internal/export/export.go, export_test.go (Task 12, коммит 574f842)
- score.yaml, эталоны (parser/data, parser/scraper, parser/config.yaml, parser/postproc), БД — не тронуты.

ПРОВЕРКА (TDD-доказательства):

Task 10 — sources: yandex + twogis (R6, V2-SPEC §2 / RECON §4):
- RED: `go test ./internal/sources/...` → build failed: `undefined: ListURL`, `undefined: DetailURL`, `undefined: ListJobRef` (6 мест).
- GREEN: `go test ./internal/sources/...` → ok по обоим пакетам.
- Содержание: yandex ListURL("43","kazan","барбершоп",2) → `https://yandex.ru/maps/43/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF/?page=2` (эталон брифа, дословно); page=1 → page-параметр присутствует всегда (шаблон v1 `%d` безусловный); пробел в query → `+` в QueryEscape-виде. yandex DetailURL → `https://yandex.ru/maps/org/{slug}/{id}/` (замыкающий слэш — часть шаблона). ListJobRef R6 оба вида: («парикмахерские»,«»,3) → `парикмахерские#3`; («парикмахерские»,«парикмахерские Вахитовский»,3) → `парикмахерские@парикмахерские Вахитовский#3` (ref — внутренняя строка jobs, query в нём не кодируется). twogis ListURL page=1/0 → без `/page`, page=2 → `.../search/%D0%B1%D0%B0.../page/2`, page=80 (капа max_pages эталона); DetailURL → `https://2gis.ru/{city}/firm/{id}`. Все эталонные строки вшиты в тесты независимо от реализации (эталонные файлы v1 не читаются).

Task 11 — verify: query/key (R1/§11a, RECON §1 site_checks.query):
- RED: `go test ./internal/verify/` → build failed: `undefined: Query`, `undefined: FormatPhone`, `undefined: Key`.
- GREEN: `go test ./internal/verify/` → `ok evanora/parser/v2/internal/verify`.
- Содержание: Query(эталон RECON §1, 3 телефона) → `Межрегиональный клинико-диагностический центр +7 843 291-10-16`; перестановка телефонов не меняет минимум (R4); nil/пустой список → только имя; FormatPhone("78432911016") → `+7 843 291-10-16`, «abc»/10 цифр/12 цифр/«8»-префикс/пустая → `""`; Key — 32 hex-символа нижнего регистра, сверка с независимыми векторами SHA-256 (sha256("")[:16] = e3b0c44298fc1c149afbf4c8996fb924, sha256("a")[:16] = ca978112ca1bbdcafac231b39a23dc4d), стабилен, Key("") ≠ Key("a"). Ключ совместим с док-комментарием store.SiteCheck (sha256(query)[:32 hex], R1). Телефон в Query — лексикографический минимум по копии слайса (слайс вызывающего не мутируется).

Task 12 — export: контракт 24 колонок + status-JSON (R8, V2-SPEC §7/§11):
- RED: `go test ./internal/export/` → build failed: `undefined: CSVHeader`, `undefined: FileNames`, `undefined: Status`.
- GREEN: `go test ./internal/export/` → `ok evanora/parser/v2/internal/export`.
- Содержание: len(CSVHeader)==24; CSVHeader[0:22] join(";") == эталонной строке 22 колонок v1 (RECON §9, вшита в тест независимой строкой); CSVHeader[22:24] == [last_review_at, branch_count]; len(FileNames)==13 и точный состав/порядок (leads.csv…summary.json); json.Marshal заполненного Status — точное совпадение с эталоном §11 (порядок ключей city→status→started_at→finished_at→stats→orgs…site_checks→social_checks, snake_case, sent_tg:0); json.Marshal(Status{}) содержит `city`,`stats`,`site_checks`,`social_checks`, `"sent_tg":0` и `"finished_at":null` при nil (порядок ключей проверен индексами).

Финал по всему модулю parser/v2 (свежий прогон -count=1):
- `go test ./...` → ok: cli, config, dedup, export, match, normalize, score, solvency, sources/twogis, sources/yandex, store, threshold, verify (корень модуля — без тестов).
- `go vet ./...` → чисто (без вывода).
- `gofmt -l .` (в parser/v2) → пусто.

Само-ревью:
- Task 10: пустой query в yandex.ListURL дал бы `search//?page=n` — шаблон форматировщика таков и в v1 (query пуст не бывает: v1 подставляет rubric), поведение зафиксировано в док-комментарии; ListJobRef не кодирует query намеренно (ref — не URL). Нерабочих зависимостей нет, пакеты не импортируют ничего из parser/v2.
- Task 11: Query при непустом, но неформат-способном телефоне не оставляет хвостовой пробел (guard, задокументирован в комментарии) — в реальных данных phones уже «7XXXXXXXXXX», ветка недостижима. FormatPhone строгий (ровно 11 цифр с ведущей «7»), нормализация не дублируется (это normalize.Phone, Ф4).
- Task 12: Status/Stats — «сырые» данные по брифу (FinishedAt *string, map-ы для site_checks/social_checks); точный JSON-контракт (включая лексикографический порядок ключей map-ов — детерминизм Go) закреплён тестом на точное совпадение строки. store.Lead упомянут только в док-комментарии — импорт internal/store не нужен, пакет остаётся чистым.

НЕ УДАЛОСЬ: —

РИСКИ:
- Порядок ключей site_checks/social_checks в JSON статуса зависит от сортировки map-ов Go (лексикографический) — он детерминирован и закреплён тестом, но если позже решат заменить map-ы структурами (для фиксированного порядка §11a «found, not_found, inconclusive, skipped»), тест TestStatusJSON надо будет обновить вместе с ними.
- Query при непустом списке «мусорных» телефонов возвращает только имя (guard против хвостового пробела); если дискретная семантика «мусорный телефон → всё равно append» потребуется — уточнить на Ф4.
- Ref-формат ListJobRef (`rubric@query#page`) — формат из брифа; фактические ref-строки jobs эталонной БД не сверялись по-байтово (в RECON формата ref нет) — парсинг ref в Ф4 должен опираться на тот же формат.

Коммиты (локально, без push):
- efc9b75 feat(v2): sources — URL-шаблоны v1 и форматы джобов R6
- b0b340e feat(v2): verify — query/key по R1/§11a (сеть — Ф4)
- 574f842 feat(v2): export — контракт 24 колонок и status-JSON (R8)
