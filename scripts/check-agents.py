#!/usr/bin/env python3
# scripts/check-agents.py — проверка каркаса агентов «Витрина»:
#   YAML frontmatter всех .opencode/agent/*.md + валидность opencode.jsonc + default_agent.
# Запуск из корня репозитория:
#   Windows-консоль (pwsh): $env:PYTHONUTF8='1'; python scripts/check-agents.py
#   bash:                  PYTHONUTF8=1 python scripts/check-agents.py
# Файлы открываются с encoding='utf-8'; вывод — без эмодзи, кириллица безопасна.

import glob
import json
import os
import re
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))

# Windows-консоль по умолчанию cp1251/cp1252 и падает на кириллице — форсируем utf-8.
sys.stdout.reconfigure(encoding="utf-8", errors="replace")

fail = []

try:
    import yaml
except ImportError:
    print("нет модуля PyYAML — установи: pip install pyyaml")
    sys.exit(2)

REQUIRED_COMMON = ("description", "mode", "steps", "permissions")

for path in sorted(glob.glob(os.path.join(ROOT, ".opencode", "agent", "*.md"))):
    name = os.path.basename(path)
    with open(path, encoding="utf-8") as f:
        text = f.read()

    m = re.match(r"^---\r?\n(.*?)\r?\n---\r?\n", text, re.S)
    if not m:
        fail.append(f"{name}: нет блока frontmatter")
        continue
    try:
        fm = yaml.safe_load(m.group(1))
    except Exception as e:
        fail.append(f"{name}: YAML не парсится: {e}")
        continue

    missing = [k for k in REQUIRED_COMMON if k not in fm]
    # model обязательна сабагентам; primary, наследующий дефолт из opencode.jsonc, — не ошибка.
    if fm.get("mode") == "subagent" and "model" not in fm:
        missing.append("model")
    if missing:
        fail.append(f"{name}: нет полей {missing}")
        continue

    if fm.get("mode") not in ("primary", "subagent", "all"):
        fail.append(f"{name}: mode={fm.get('mode')!r} — не primary/subagent/all")
    if not isinstance(fm.get("steps"), int) or fm["steps"] < 1:
        fail.append(f"{name}: steps должен быть целым > 0")

    perms = fm.get("permissions")
    if not isinstance(perms, list) or not perms:
        fail.append(f"{name}: permissions пуст или не список")
        continue
    for p in perms:
        if set(p) != {"action", "resource", "effect"} or p["effect"] not in ("allow", "ask", "deny"):
            fail.append(f"{name}: правило без action/resource/effect или с чужим effect: {p}")
    # Сабагенты не зовут сабагентов.
    if fm.get("mode") == "subagent" and not any(
        p["action"] == "subagent" and p["effect"] == "deny" for p in perms
    ):
        fail.append(f"{name}: сабагент должен иметь subagent deny")

    print(f"OK {name}: mode={fm['mode']} model={fm.get('model', '(наследует дефолт)')} "
          f"steps={fm['steps']} правил={len(perms)}")

# opencode.jsonc: полнострочные //-комментарии выкидываем, остальное — валидный JSON.
with open(os.path.join(ROOT, "opencode.jsonc"), encoding="utf-8") as f:
    raw = f.read()
stripped = "\n".join(l for l in raw.splitlines() if not l.strip().startswith("//"))
try:
    cfg = json.loads(stripped)
except Exception as e:
    fail.append(f"opencode.jsonc: не JSON: {e}")
    cfg = None

if cfg is not None:
    agents = {os.path.splitext(os.path.basename(p))[0]
              for p in glob.glob(os.path.join(ROOT, ".opencode", "agent", "*.md"))}
    default_agent = cfg.get("default_agent")
    if default_agent and default_agent not in agents:
        fail.append(f"opencode.jsonc: default_agent={default_agent!r} не совпадает ни с одним агентом: {sorted(agents)}")
    print(f"OK opencode.jsonc: model={cfg.get('model')} default_agent={default_agent}")

print()
print("ИТОГ:", "FAIL" if fail else "PASS")
for item in fail:
    print("  -", item)
sys.exit(1 if fail else 0)
