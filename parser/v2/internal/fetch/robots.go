// robots.txt-слой v2 (R3): минимальный парсер правил и проверка доступа
// пути по группе User-agent. Парсер пишется вручную — colly/robotstxt
// запрещён (бриф Ф4); точная семантика robots v1 неизвестна (PARITY-план
// Ф4, §Отклонения), поэтому поддержано минимальное ядро формата: группы
// по User-agent, префиксные Disallow/Allow, пустой «Disallow:».
package fetch

import (
	"context"
	"errors"
	"net/url"
	"strings"
)

// ErrRobots — отказ по robots.txt (R3). Текст — строка v1 дословно.
var ErrRobots = errors.New("URL blocked by robots.txt")

// robotsRule — одно правило группы: префикс пути и его смысл
// (allow=false — это Disallow).
type robotsRule struct {
	prefix string
	allow  bool
}

// robotRules — правила одной группы User-agent. Без правил (в т.ч. битый,
// пустой или отсутствующий robots.txt) — разрешено всё.
type robotRules struct {
	rules []robotsRule
}

// allowed проверяет путь path (u.Path запрошенного URL): побеждает самый
// длинный совпавший префикс, при равной длине — Allow; не совпал ни один
// префикс — разрешено.
func (r *robotRules) allowed(path string) bool {
	best := -1
	allow := true
	for _, rule := range r.rules {
		if !strings.HasPrefix(path, rule.prefix) {
			continue
		}
		if len(rule.prefix) > best || (len(rule.prefix) == best && rule.allow) {
			best = len(rule.prefix)
			allow = rule.allow
		}
	}
	return allow
}

// parseRobots — минимальный парсер robots.txt v2: группы по User-agent
// (подряд идущие user-agent — одна группа; правила открывают новую),
// точное совпадение имени агента (регистр не важен) либо группа «*»;
// пустой «Disallow:» — полное разрешение; строки без известных директив
// игнорируются (битый текст → allow-all). Wildcards «*»/«$» внутри пути
// не поддерживаются (минимальное ядро, PARITY).
func parseRobots(txt string, userAgent string) *robotRules {
	type group struct {
		agents []string
		rules  []robotsRule
	}
	var groups []group
	var cur *group

	for _, line := range strings.Split(txt, "\n") {
		// Хвостовой комментарий и пробелы в разборе не участвуют.
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		dir, value, ok := strings.Cut(line, ":")
		if !ok {
			continue // строка без директивы — игнор
		}
		dir = strings.ToLower(strings.TrimSpace(dir))
		value = strings.TrimSpace(value)
		switch dir {
		case "user-agent":
			// Новая группа: первая строка файла или user-agent после правил.
			if cur == nil || len(cur.rules) > 0 {
				groups = append(groups, group{})
				cur = &groups[len(groups)-1]
			}
			if value != "" {
				cur.agents = append(cur.agents, value)
			}
		case "allow", "disallow":
			if cur == nil || value == "" {
				// Правила до любой user-agent игнорируются; пустое значение
				// — «Disallow:» = полное разрешение (ничего не запрещает),
				// т.е. группа без непустых правил даёт allow-all.
				continue
			}
			cur.rules = append(cur.rules, robotsRule{prefix: value, allow: dir == "allow"})
		default:
			// Неизвестные директивы (crawl-delay, sitemap и пр.) — игнор.
		}
	}

	// Своя группа по имени агента; иначе — группа «*»; иначе — allow-all.
	for i := range groups {
		for _, a := range groups[i].agents {
			if strings.EqualFold(a, userAgent) {
				return &robotRules{rules: groups[i].rules}
			}
		}
	}
	for i := range groups {
		for _, a := range groups[i].agents {
			if a == "*" {
				return &robotRules{rules: groups[i].rules}
			}
		}
	}
	return &robotRules{}
}

// robotsAllowed решает, разрешает ли robots.txt хоста путь URL. Правила
// кэшируются на клиенте по ключу «scheme://host»; при конкурентном первом
// доступе возможна повторная загрузка /robots.txt одного хоста — мьютекс
// защищает только карту кэша. Загрузка идёт одним запросом request
// (пауза/timeout клиента, НЕ Fetch-ретраи); любой сбой загрузки/парсинга
// (сеть, не-2xx, мусор) → allow-all (выбор v2, PARITY), результат сбоя
// тоже кэшируется, чтобы хост не дёргался повторно. Отмена ctx во время
// загрузки не отдельная ошибка: загрузка завершится allow-all, а основной
// запрос прервётся штатной ошибкой request.
func (c *Client) robotsAllowed(ctx context.Context, rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		// URL не разобрался — robots не проверить, пусть решает сам запрос.
		return true
	}
	key := u.Scheme + "://" + u.Host

	c.robotsMu.Lock()
	rules, ok := c.robots[key]
	c.robotsMu.Unlock()
	if ok {
		return rules.allowed(u.Path)
	}

	txt, err := c.request(ctx, key+"/robots.txt")
	if err != nil {
		rules = &robotRules{} // сбой загрузки → allow-all
	} else {
		rules = parseRobots(txt, c.opts.UserAgent)
	}
	c.robotsMu.Lock()
	c.robots[key] = rules
	c.robotsMu.Unlock()
	return rules.allowed(u.Path)
}
