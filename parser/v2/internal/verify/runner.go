// Runner site_checks (V2-SPEC §11a, R1): последовательная обработка лидов —
// query/key (verify.Query/Key), кэш store.site_checks, бюджет НОВЫХ сетевых
// проверок (site+socials — общий счётчик Runner.budget), skipped при
// выключенном verify. Ретраев НЕТ: сетевой сбой → inconclusive, кэшируемый
// с тем же TTL (§11a).
package verify

import (
	"context"
	"net/http"
	"time"

	"evanora/parser/v2/internal/store"
)

// LeadRef — общий вход раннера: RunSiteChecks использует Name/Phones,
// RunSocials — Socials. Ф6 фильтрует и сортирует лидов до раннера (§11a).
type LeadRef struct {
	ID      int64
	Name    string
	Phones  []string
	Socials []string
}

// Runner — раннер verify-фазы. Теперь/паузы/HTTP — инъекции для тестов
// (NewRunner задаёт боевые дефолты: time.Now/time.Sleep/клиент с UA и
// TimeoutMS); тесты подменяют поля напрямую.
type Runner struct {
	Store     *store.Store
	UserAgent string
	TimeoutMS int // verify.timeout_ms
	DelayMS   int // verify.delay_ms — пауза между СЕТЕВЫМИ проверками
	MaxPerRun int // общий бюджет НОВЫХ сетевых проверок (site+socials)
	CacheDays int
	Enabled   bool // verify.enabled

	Booking, Socials, IgnoreSite []string

	Now   func() time.Time
	Sleep func(time.Duration)
	HTTP  *http.Client

	budget int // израсходовано новых проверок в этом прогоне
}

// uaTransport — RoundTripper-обёртка дефолтного клиента: выставляет
// заголовок User-Agent перед запросом (§11a анти-бот: DDG не должен видеть
// «Go-http-client/1.1»). base — нижележащий транспорт (nil →
// http.DefaultTransport).
type uaTransport struct {
	ua   string
	base http.RoundTripper
}

func (t uaTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())
	r.Header.Set("User-Agent", t.ua)
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(r)
}

// newHTTPClient — клиент verify по умолчанию: таймаут TimeoutMS и
// User-Agent через транспорт-обёртку uaTransport. UA/timeout живут в
// клиенте (Task 5: fetchDDG остаётся без знания о заголовках).
func newHTTPClient(userAgent string, timeoutMS int) *http.Client {
	return &http.Client{
		Timeout:   time.Duration(timeoutMS) * time.Millisecond,
		Transport: uaTransport{ua: userAgent, base: http.DefaultTransport},
	}
}

// NewRunner — Runner с боевыми инъекциями: Now = time.Now, Sleep =
// time.Sleep, HTTP = клиент с UserAgent и таймаутом TimeoutMS
// (newHTTPClient); тесты подменяют поля напрямую.
func NewRunner(store *store.Store, userAgent string, timeoutMS, delayMS, maxPerRun, cacheDays int, enabled bool, booking, socials, ignoreSite []string) *Runner {
	return &Runner{
		Store:      store,
		UserAgent:  userAgent,
		TimeoutMS:  timeoutMS,
		DelayMS:    delayMS,
		MaxPerRun:  maxPerRun,
		CacheDays:  cacheDays,
		Enabled:    enabled,
		Booking:    booking,
		Socials:    socials,
		IgnoreSite: ignoreSite,
		Now:        time.Now,
		Sleep:      time.Sleep,
		HTTP:       newHTTPClient(userAgent, timeoutMS),
	}
}

// SiteStats — итоги RunSiteChecks по прогону: результаты сетевых проверок
// (Found/NotFound/Inconclusive), Skipped (выключен verify / бюджет
// исчерпан) и Cached (бесплатные кэш-хиты — сети и бюджета не тратят).
type SiteStats struct {
	Found        int
	NotFound     int
	Inconclusive int
	Skipped      int
	Cached       int
}

// RunSiteChecks проходит лидов в порядке входа: query = Query(name, phones),
// key = Key(query). Свежий кэш → результат из кэша (Cached++, сети и
// бюджета нет). Иначе при исчерпанном бюджете → Skipped++ (кэш НЕ пишется,
// сети нет). Иначе budget++, сетевая проверка (пауза DelayMS внутри
// fetchDDG — одна на СЕТЕВУЮ проверку) и PutSiteCheck — включая
// inconclusive. Enabled=false → ВСЕ лиды Skipped (сети нет, кэш не читается
// и не пишется). Ошибка БД прерывает обход.
func (r *Runner) RunSiteChecks(ctx context.Context, leads []LeadRef) (SiteStats, error) {
	var st SiteStats
	if !r.Enabled {
		st.Skipped = len(leads)
		return st, nil
	}
	// Guard от прямой сборки структуры без NewRunner (дефолты те же).
	if r.Now == nil {
		r.Now = time.Now
	}
	if r.Sleep == nil {
		r.Sleep = time.Sleep
	}
	if r.HTTP == nil {
		r.HTTP = newHTTPClient(r.UserAgent, r.TimeoutMS)
	}

	for _, lead := range leads {
		if err := ctx.Err(); err != nil {
			return st, err
		}
		query := Query(lead.Name, lead.Phones)
		key := Key(query)

		// Кэш-хит: запись свежее verify.cache_days — сети и бюджета нет.
		if c, found, err := r.Store.SiteCheck(key); err != nil {
			return st, err
		} else if found && fresh(c.CheckedAt, r.Now(), r.CacheDays) {
			st.Cached++
			continue
		}

		// Бюджет исчерпан: skipped, кэш не пишется, сети нет (§11a).
		if r.budget >= r.MaxPerRun {
			st.Skipped++
			continue
		}
		r.budget++

		pageHTML, ok := fetchDDG(ctx, r.HTTP, r.Sleep, r.DelayMS, query)
		status, foundURL := StatusInconclusive, ""
		if ok {
			status, foundURL = classifySite(pageHTML, r.Booking, r.Socials, r.IgnoreSite)
		}
		// Запись кэша: inconclusive кэшируется с тем же TTL (§11a).
		if err := r.Store.PutSiteCheck(store.SiteCheck{
			Key:       key,
			Query:     query,
			Status:    status,
			URL:       foundURL,
			CheckedAt: r.Now(),
		}); err != nil {
			return st, err
		}
		switch status {
		case StatusFound:
			st.Found++
		case StatusNotFound:
			st.NotFound++
		default:
			st.Inconclusive++
		}
	}
	return st, nil
}
