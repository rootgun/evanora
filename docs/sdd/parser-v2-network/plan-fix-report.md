# Отчёт: точечная правка плана Ф4 (Task 8 Step 1)

СТАТУС: done

СДЕЛАНО:
- В Task 8 Step 1 заменён устаревший пример по-лидовых результатов `[2,0]/[1,1]` на `Live/Checked [2,2]/[1,2] (checked = alive+dead, R12)`.
- Остальной текст файла не изменён (1 insertion, 1 deletion).

ФАЙЛЫ:
- docs/superpowers/plans/2026-12-02-parser-v2-network.md (изменён)
- .superpowers/sdd/parser-v2-network/plan-fix-report.md (этот отчёт)

ПРОВЕРКА:
- `[IO.File]::ReadAllText("docs/superpowers/plans/2026-12-02-parser-v2-network.md").Contains("[2,2]/[1,2]")` → True; `.Contains("[2,0]/[1,1]")` → False. Оба факта подтверждены.
- `git status --porcelain` до коммита: изменён только план; после коммита — чисто (кроме untracked `.superpowers/`).
- Коммит: c7ab8f5 `docs(v2): план Ф4 — пример per-lead [2,2]/[1,2] (checked=alive+dead, фикс ревью T7+T8)`.

НЕ УДАЛОСЬ: —

РИСКИ:
- Push не делался (по заданию): коммит только локально в main.
- Git предупредил о нормализации LF→CRLF для файла; рабочая копия прочитана корректно, проверка на содержимом пройдена.
