# SDD ledger — plan: PLAN.md (корень репо, «Доставка лидов в Telegram»)

План активен с 2026-12-12, 7 вех M1–M7. Спека: docs/TELEGRAM-DELIVERY-DESIGN.md (прочтена целиком; при расхождении приоритет у спеки, расхождение фиксируется в docs/DECISIONS.md).

Команда: dev — opencode-go/deepseek-v4.1-flash#high (реализация), reviewer — opencode-go/glm-5.3-flash#high (ревью, read-only), scout — opencode-go/beam-contributor#high (дампы, раздел 9 плана), janitor — opencode-go/deepseek-v4.1-flash#low (гигиена). Отчёты сабагентов — по CONTRACT.md (JSON), полный отчёт — файлом в этот workspace.

Среда: Windows, pwsh (bash недоступен — скрипты skill выполняются вручную/средствами pwsh), go1.27.4 windows/amd64 в PATH (`go version`). Ветка main, работа в текущем дереве (конвенция репо: прошлые SDD-прогоны велись на main, worktree не использовался — ruling R0). Чужие изменения рабочего дерева — НЕ коммитить: CONTRACT.md, scripts/deploy-demo.sh (M), agents_n8n/, .opencode/ (untracked). Локальные проверки: cd parser/v2; go test -count=1 ./...; go vet ./...; gofmt -l .

BASE до M1: 4f377a9 (+ док-коммит с планом/спекой, см. R1).

## Rulings

- R0 (2026-12-12): workspace = docs/sdd/telegram-delivery/, работа на main без worktree — конвенция репо (леджеры SDD в docs/sdd, коммит 4f377a9; прошлые прогоны на main). Цена ошибки: конфликт с чужими изменениями дерева — они изолированы (не коммитятся).
- R1 (2026-12-12): PLAN.md и docs/TELEGRAM-DELIVERY-DESIGN.md untracked — коммитятся до M1 (`docs:`), т.к. план — единственный источник правды и прошлые планы коммитились (e96425b и др.). Цена ошибки: потеря плана при сбросе дерева; откат = git revert.
- R2 (2026-12-12): parser-run.sh при DOW не из {1,3,5} — exit 0 с сообщением (спека §7.1 «если не Пн/Ср/Пт — выходит 0»); план M5 шаг 2 («прогнать DOW 1..7») понимается как проверка этого отказа. Таймер стреляет только Пн/Ср/Пт — скрипт вторая линия защиты. Цена ошибки: лишний прогон в нецелевой день — повторный слайс, не потеря данных.
- R3 (2026-12-12): M2 шаг 5 «C с телефоном» — C вставляется с tier='C' (фильтр tier IN ('A','B') иначе неоткуда сработать; A' — с сайтом, B' — без телефона). Цена ошибки: тест невыполним — обнаружится на шаге 5.
- R4 (2026-12-12): M1 usage() дополнить упоминанием -niche/-district (строка справки в cli.go:103-104), план не оговаривает — консистентность CLI. Цена ошибки: нулевая.

## Pre-flight (2026-12-12)

| Пара/веха | Производит → потребляет | Вывод |
|---|---|---|
| M1 → M5 | флаги -niche (строка), -district (повторяемый), exitUsage=2 → parser-run.sh вызывает scraper2 run -niche X -district Y | Согласовано: stringList уже есть (cli.go:29), exitUsage=2 есть (cli.go:14) |
| M2 → M3 | export.WriteLeadsCSV/WriteLeadsJSONL/WriteBriefsJSONL (io.Writer), store.OpenReadOnly, NotifyCandidates(limit), CountLeadsCreatedAfter → BuildBatch/Run | Сигнатуры в плане совпадают с определёнными в M2 |
| M3 → M4 | notify.Options/Run без Sender → M4 добавляет Sender Sender | Поле добавляется, M3-тесты не ломают (Options литерально расширяется) |
| M4 → M5/M6 | бинарник notifier (-config -state -out -limit -dry-run) → notifier.service (-config -state -limit) | Совпадает; -out по умолчанию от StatePath |
| M2 внутренняя | api_test берёт store.Lead из фикстуры json_test.go | Тот же пакет export — доступ к non-exported хелперам есть |
| M2 шаг 5 | условие выборки has_phone=1, tier IN ('A','B'), site_yandex=0, site_2gis=0 | C должен быть tier C — ruling R3 |
| M3 → M2 | LastRun, CountLeadsCreatedAfter(lastRun.StartedAt) | Запрос created_at >= t — согласовано со спекой §7.6 |
| M1 внутренняя | newFlagSet общий для 4 команд; валидация только для run после openApp (нужен cfg) | План сам оговаривает; usage-строка — ruling R4 |
| M2 внутренняя | рефакторинг писателей на io.Writer, golden-тесты байт-в-байт | writeJSONEnc(w *os.File) → io.Writer — сигнатура совпадает с планом |
| M4 → спека | «нет ни одного прогона — алерт «парсер ещё не запускался»» (спека §7.6) | План M4 шаг 8 не оговаривает явно — включено в бриф M4 как требование спеки |

Конфликтов плана со спекой, кроме оговорённых уточнений (будни вместо каждый день; без авто-пополнения), нет. LIMIT 500 (план) против LIMIT 50 (пример спеки §7.2) — план уточняет размер выборки, не конфликт (спека допускает чтение sent в память; 500 даёт запас для remaining).

## Журнал

- 2026-12-12: план и спека прочитаны, префлайт-скан выполнен, rulings R0–R4 записаны. Диспатч M1 → dev (deepseek-v4.1-flash#high).
- 2026-12-12: M1 impl done (dev, ses_d9450971dffeWFv5KvpkIDBMdK): флаги -niche/-district, validateSlice (гейт cmd==run после openApp), prepareListJobs три ветви рубрик/районов, usage+R4; 4 теста через реальный run. RED: build fail на новых полях; GREEN: 15 пакетов ok, vet/gofmt чисто. Отклонение: ожидание базовых refs теста исправлено на клиника#1 (факт list_test.go:176, формат rubric#page) — ревью признало коррекцией теста, не находкой. Коммит 90c9828 (4548f42..90c9828, 3 файла). Review-package: m1-review-diff.txt.
- 2026-12-12: M1 review (reviewer, glm-5.3-flash#high, ses_d944c2d09ffeDIarhLLYU1EIyx): **Spec ✅ / Approved**, Critical 0, Important 0. Minor (3, не блокируют, на финальное ревью): (m1-minor-1) run_test.go:443-446 проверка «нет района Район» мертва (дублирует slices.Equal) — удалить или прокомментировать; (m1-minor-2) run.go:147 алиас cfg.Districts без копии — без мутаций, ок, при будущих правках не мутировать; (m1-minor-3) validateSlice принимает *app, использует только cfg — сузить при росте. ⚠️ Прогоны шага 7 приняты по отчёту — на merge-ревью ветки можно повторить.
- 2026-12-12: **Task M1: complete (commits 4548f42..90c9828, review clean, 3 Minor в ledger).** BASE для M2: 90c9828. Диспатч M2 → dev (новая сессия).
- 2026-12-12: M2 impl done (dev, ses_d944a9728ffekTq0kEZixA74yt): 8 сигнатур дословно (export/api.go: LeadJSON/LeadBrief/WriteLeadsCSV/JSONL/BriefsJSONL; store/notify.go: OpenReadOnly/NotifyCandidates/CountLeadsCreatedAfter), писатели на io.Writer, файловые обёртки тонкие, mode=ro без схемы, TestOpenReadOnlyMissing. RED→GREEN обе части; suite 17 пакетов ok, vet/gofmt чисто. Сверх шагов: TestCountLeadsCreatedAfter (легитимно — тест интерфейса M3, граница >= включительная). Коммит c0cea12 (d134121..c0cea12, 6 файлов). Review-package: m2-review-diff.txt (перегенерирован на d134121..c0cea12 — первый заход 90c9828..c0cea12 зацепил док-коммит книги).
- 2026-12-12: M2 review (reviewer, glm-5.3-flash#high, ses_d94457a5fffepqBe5T7q2YDiqr): **Spec ✅ / Approved**, Critical 0, Important 0. Писатели сверены построчно — байты CSV/JSONL/brief не изменились, WriteAll/golden не тронуты. Minor (3): (m2-minor-1) notify.go:19 DSN без URL-экранирования пути (?/#/% сломают URI; пробел покрыт тестом) — чинить url.PathEscape при необходимости; (m2-minor-2) api_test.go:122-139 name/file дублируют друг друга в таблице cases — косметика; (m2-minor-3) TestCountLeadsCreatedAfter сверх шагов — признан легитимным. ⚠️ Прогоны шага 9 — по отчёту, повторить на финальном ревью ветки.
- 2026-12-12: **Task M2: complete (commits d134121..c0cea12, review clean, 3 Minor в ledger).** BASE для M3: c0cea12. Диспатч M3 → dev (новая сессия).
- 2026-12-12: M3 impl done (dev, ses_d94446319ffem68LJvehE3Zkyw): internal/notify (state/select/batch/run) + cmd/notifier, 5 тестов на настоящем SQLite/zip; Pick разнообразие [2,4,5] и добор по score; slug суффикс внутри 40; pruning 30/30 регрессионный; живой dry-run zip 7 файлов, sent пуст. RED→GREEN по шагам; suite 17 пакетов ok, vet/gofmt чисто. Коммит b2df8e3 (f301282..b2df8e3, 9 файлов, 1291 вставка). Review-package: m3-review-diff.txt.
- 2026-12-12: M3 review (reviewer, glm-5.3-flash#high, ses_d943bccb5ffeqqC9ogJ1Qz0zRv): **Spec ✅ / Approved**, Critical 0, Important 0. Minor (5): (m3-minor-1) writeLeadFile дублирует writeJSONFile — свести; (m3-minor-2) коллизия slug (имя+первые 8 hex) перезапишет карточку — страховка при сборе отправок в M4; (m3-minor-3) defer Close без обработки ошибок (read-only — ок, Windows-нюанс state.Close); (m3-minor-4) run_id в summary.json — Extra, но безобидно (M4-приёмка не считать изменой контракта); (m3-minor-5) укр-буквы в транслите — данные. ⚠️ Прогоны и живой dry-run — по отчёту.
- 2026-12-12: **Task M3: complete (commits f301282..b2df8e3, review clean, 5 Minor в ledger).** BASE для M4: b2df8e3. Диспатч M4 → dev (новая сессия); в диспатч — указатель на m3-minor-2 (страховка коллизии slug в M4).
