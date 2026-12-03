// verify.go — verify- и solvency-фазы прогона (Task 5, §3/§11a/R14):
// solvencyInput — сборка solvency.Input из store.Lead (мессенджер-
// подмножество — выбор v2, PARITY §9), runVerifyPhase — RunSiteChecks
// строго до RunSocials на ОДНОМ Runner (общий бюджет site+socials,
// результаты RunSocials → UpdateLeadSocials по индексам),
// runSolvencyPhase — solvency.Compute один раз после verify (R14).
package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"evanora/parser/v2/internal/normalize"
	"evanora/parser/v2/internal/solvency"
	"evanora/parser/v2/internal/store"
	"evanora/parser/v2/internal/verify"
)

// messengerHosts — хосты-мессенджеры для reachability (R13):
// подмножество domains.socials; точный список v1 не восстановлен
// (выбор v2, пари — см. PARITY §9).
var messengerHosts = map[string]bool{
	"wa.me":        true,
	"whatsapp.com": true,
	"t.me":         true,
	"telegram.me":  true,
	"max.ru":       true,
}

// isMessengerHost — хост — мессенджер: точное совпадение или поддомен
// (суффикс «."+домен, как в normalize.hostMatches): chat.whatsapp.com —
// мессенджер, потому что whatsapp.com в списке.
func isMessengerHost(host string) bool {
	for d := range messengerHosts {
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

// solvencyInput собирает solvency.Input из лида: LastReviewAt/BranchCount —
// как в БД (nil — нет данных), HasPhone — телефон есть, HasMessenger —
// есть ссылка лида с хостом из messengerHosts, SocialsLive/Checked —
// поля лида (результаты verify), SiteYandex/Site2gis — флаги лида.
// Функция общая: runSolvencyPhase (Task 5) и cmdRecompute (Task 6,
// без verify — кэш social_checks не читается).
func solvencyInput(l store.Lead) solvency.Input {
	in := solvency.Input{
		Reviews:        l.Reviews,
		Rating:         l.Rating,
		LastReviewAt:   l.LastReviewAt,
		Niche:          l.Niche,
		BranchCount:    l.BranchCount,
		HasPhone:       l.Phone != "",
		SocialsTotal:   len(l.Socials),
		SocialsLive:    l.SocialsLive,
		SocialsChecked: l.SocialsChecked,
		SiteYandex:     l.SiteYandex,
		Site2gis:       l.Site2gis,
	}
	for _, s := range l.Socials {
		if isMessengerHost(normalize.HostOf(s)) {
			in.HasMessenger = true
		}
	}
	return in
}

// verifyRunner — Runner verify-фазы: прод создаёт через verify.NewRunner
// (боевые Now/Sleep/HTTP из конфига) и кэширует в p.runner — ОДИН Runner
// на прогон, общий бюджет site+socials. Поле p.runner — инъекция тестов
// (подменяют напрямую, как p.fetchPage — стаб без сети).
func (p *pipeline) verifyRunner() *verify.Runner {
	if p.runner == nil {
		c := p.a.cfg
		p.runner = verify.NewRunner(p.a.st, c.UserAgent,
			c.Verify.TimeoutMS, c.Verify.DelayMS, c.Verify.MaxPerRun,
			c.Verify.CacheDays, c.Verify.Enabled,
			c.Domains.Booking, c.Domains.Socials, c.Domains.IgnoreSite)
	}
	return p.runner
}

// leadPhones — Phone лида «p1, p2» → []string{p1, p2}; пустой → nil.
func leadPhones(phone string) []string {
	if phone == "" {
		return nil
	}
	return strings.Split(phone, ", ")
}

// runVerifyPhase — verify-фаза (§11a): лиды прогона → siteLeads (без
// своего сайта: site_yandex=0 && site_2gis=0) и socialLeads (непустые
// socials), оба в порядке id ASC (LeadsByRun). Порог R5 применён в точке
// (б) (buildLeads создаёт только passing-лидов; ниже порога в текущий
// run_id не попадают) — §11a «passing-лидов» здесь по построению, повторная
// проверка threshold НЕ нужна (R5 ровно две точки). RunSiteChecks строго
// до RunSocials на одном Runner (общий бюджет); результаты RunSocials →
// UpdateLeadSocials по индексам (results[i] ↔ socialLeads[i]). Отмена
// ctx — ошибка фазы; вердикты незавершённых проверок не кэшируются
// (контракт Ф4 в Runner).
func (p *pipeline) runVerifyPhase(ctx context.Context, runID int64) (verify.SiteStats, verify.SocialStats, error) {
	var siteStats verify.SiteStats
	var socialStats verify.SocialStats

	leads, err := p.a.st.LeadsByRun(runID)
	if err != nil {
		return siteStats, socialStats, fmt.Errorf("leads run %d: %w", runID, err)
	}
	var siteLeads, socialLeads []verify.LeadRef
	for _, l := range leads {
		if !l.SiteYandex && !l.Site2gis {
			siteLeads = append(siteLeads, verify.LeadRef{
				ID: l.ID, Name: l.Name, Phones: leadPhones(l.Phone),
			})
		}
		if len(l.Socials) > 0 {
			socialLeads = append(socialLeads, verify.LeadRef{
				ID: l.ID, Name: l.Name, Phones: leadPhones(l.Phone), Socials: l.Socials,
			})
		}
	}

	runner := p.verifyRunner()
	siteStats, err = runner.RunSiteChecks(ctx, siteLeads)
	if err != nil {
		return siteStats, socialStats, fmt.Errorf("site checks: %w", err)
	}
	// RunSiteChecks строго до RunSocials (§11a): общий бюджет Runner.
	results, st, err := runner.RunSocials(ctx, socialLeads)
	if err != nil {
		return siteStats, st, fmt.Errorf("social checks: %w", err)
	}
	socialStats = st
	for i, ref := range socialLeads {
		if err := p.a.st.UpdateLeadSocials(ref.ID, results[i].Live, results[i].Checked); err != nil {
			return siteStats, socialStats, fmt.Errorf("update lead %d socials: %w", ref.ID, err)
		}
	}
	return siteStats, socialStats, nil
}

// applySolvency записывает результат solvency в строку лида (R14:
// solvency/tier/why считаются ОДИН раз; Score=Value=Solvency, Why =
// SolvencyWhy; остальные поля лида уже в строке — UpsertLead обновляет
// их прочитанными значениями, id/created_at не трогаются).
func applySolvency(l *store.Lead, res solvency.Result) {
	l.Score = res.Value
	l.Value = res.Value
	l.Solvency = res.Value
	l.Tier = res.Tier
	l.Why = res.Why
	l.SolvencyWhy = res.Why
}

// runSolvencyPhase — solvency-фаза (R14): лиды прогона (уже с
// socials_live/checked от verify) → solvency.Compute → UpsertLead.
func (p *pipeline) runSolvencyPhase(runID int64) error {
	leads, err := p.a.st.LeadsByRun(runID)
	if err != nil {
		return fmt.Errorf("leads run %d: %w", runID, err)
	}
	now := time.Now()
	for _, l := range leads {
		res := solvency.Compute(solvencyInput(l), p.a.sc, now)
		applySolvency(&l, res)
		if err := p.a.st.UpsertLead(l); err != nil {
			return fmt.Errorf("upsert lead %d: %w", l.ID, err)
		}
	}
	return nil
}
