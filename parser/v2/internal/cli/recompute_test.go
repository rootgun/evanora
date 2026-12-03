// Тесты команды recompute (Task 6, §11): пересчёт solvency/tier/why по
// данным лида БЕЗ verify и БЕЗ сети — кэш social_checks не читается
// (свежая alive-запись в кэше не влияет: непроверенные соцссылки дают
// признак 0 + предупреждение), WriteAll перегенерирует 13 файлов,
// -run N/последний, «прогонов нет» → exit 1.
package cli

import (
	"strings"
	"testing"
	"time"

	"evanora/parser/v2/internal/store"
	"evanora/parser/v2/internal/verify"
)

// TestCmdRecompute — лида с solvency=0 (R14-начальное) после recompute
// имеют solvency/tier/why; лид с соцссылкой и socials_checked=0 → признак
// 0 + предупреждение «проверены не все», кэш social_checks не читается
// (свежая alive-запись не влияет), сеть не дёргается; WriteAll — 13 файлов.
func TestCmdRecompute(t *testing.T) {
	a := openFixturesApp(t)
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	// Свежая alive-запись кэша по ссылке лида 2: если бы recompute (или
	// ошибочно вызванный verify) читал кэш social_checks — соцссылка
	// считалась бы проверенной.
	if err := a.st.PutSocialCheck(store.SocialCheck{
		Key:       verify.Key("https://social.example/x"),
		Status:    verify.StatusAlive,
		CheckedAt: verifyNow.Add(-time.Hour),
	}); err != nil {
		t.Fatalf("PutSocialCheck: %v", err)
	}

	// Лид 1: solvency=0 (R14-начальное), соцсеть проверена живой
	// (socials_live/checked — поля от verify-фазы), last_review_at=nil,
	// branch_count=nil.
	if err := a.st.UpsertLead(store.Lead{
		RunID: runID, Kind: "single", Name: "Шоколад", Niche: "Кофейни",
		Phone: "79001234567", HasPhone: true,
		Rating: 4.8, Reviews: 59, Fingerprint: "fp-shokolad",
		Socials:        []string{"https://social.example/y"},
		SocialsLive:    1,
		SocialsChecked: 1,
	}); err != nil {
		t.Fatalf("UpsertLead 1: %v", err)
	}
	// Лид 2: соцссылка есть, verify не проверял (checked=0) — непроверены.
	if err := a.st.UpsertLead(store.Lead{
		RunID: runID, Kind: "single", Name: "Аймеди", Niche: "Кофейни",
		Rating: 4.5, Reviews: 20, Fingerprint: "fp-aimedi",
		Socials: []string{"https://social.example/x"},
	}); err != nil {
		t.Fatalf("UpsertLead 2: %v", err)
	}

	var stderr strings.Builder
	code := cmdRecompute(a, &options{}, nil, &stderr)
	if code != 0 {
		t.Fatalf("код = %d, ожидалось 0; stderr: %s", code, stderr.String())
	}

	leads, err := a.st.LeadsByRun(runID)
	if err != nil {
		t.Fatalf("LeadsByRun: %v", err)
	}
	byName := map[string]store.Lead{}
	for _, l := range leads {
		byName[l.Name] = l
	}

	// Шоколад: solvency/tier/why записаны (R14-начальное снято).
	l1 := byName["Шоколад"]
	if l1.Solvency <= 0 || l1.Score != l1.Solvency || l1.Value != l1.Solvency {
		t.Errorf("Шоколад solvency/score/value = %v/%v/%v, хочу равные > 0",
			l1.Solvency, l1.Score, l1.Value)
	}
	if l1.Tier == "" || l1.Why == "" || l1.Why != l1.SolvencyWhy {
		t.Errorf("Шоколад tier/why = %q/%q (solvency_why %q), хочу записанные",
			l1.Tier, l1.Why, l1.SolvencyWhy)
	}
	if !strings.Contains(l1.Why, "solvency ") {
		t.Errorf("Шоколад why без «solvency X/{max}»: %q", l1.Why)
	}
	// Соцсети лида 1 не перетёрты: проверены живой — остались в why.
	if !strings.Contains(l1.Why, "живые") {
		t.Errorf("Шоколад why без «живые»: %q", l1.Why)
	}

	// Аймеди: соцссылка непроверена → признак 0 + предупреждение в why.
	l2 := byName["Аймеди"]
	if !strings.Contains(l2.Why, "проверены не все") {
		t.Errorf("Аймеди why без «проверены не все»: %q", l2.Why)
	}
	// Кэш social_checks НЕ читался (§11): socials_live/checked лида
	// не изменились, сеть не дёргалась (Runner не создавался — код
	// recompute verify не вызывает).
	if l2.SocialsLive != 0 || l2.SocialsChecked != 0 {
		t.Errorf("Аймеди socials = %d/%d, хочу 0/0 (кэш не читался)",
			l2.SocialsLive, l2.SocialsChecked)
	}

	checkExportFiles(t, a.cfg.Storage.ExportDir)
	if !strings.Contains(stderr.String(), "прогон") {
		t.Errorf("в stderr нет сводки: %q", stderr.String())
	}
}

// TestCmdRecomputeRunFlag — -run N: пересчёт указанного прогона (лид
// другого прогона не тронут); без флага — последний прогон.
func TestCmdRecomputeRunFlag(t *testing.T) {
	a := openFixturesApp(t)
	run1, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun 1: %v", err)
	}
	if err := a.st.UpsertLead(store.Lead{
		RunID: run1, Kind: "single", Name: "Шоколад", Niche: "Кофейни",
		Phone: "79001234567", HasPhone: true,
		Rating: 4.8, Reviews: 59, Fingerprint: "fp-shokolad",
	}); err != nil {
		t.Fatalf("UpsertLead: %v", err)
	}
	if _, err := a.st.CreateRun("Тест"); err != nil {
		t.Fatalf("CreateRun 2: %v", err)
	}

	// -run 1: лид прогона 1 пересчитан.
	var stderr strings.Builder
	if code := cmdRecompute(a, &options{runID: 1}, nil, &stderr); code != 0 {
		t.Fatalf("-run 1: код = %d; stderr: %s", code, stderr.String())
	}
	leads, err := a.st.LeadsByRun(run1)
	if err != nil {
		t.Fatalf("LeadsByRun: %v", err)
	}
	if len(leads) != 1 || leads[0].Solvency <= 0 || leads[0].Why == "" {
		t.Errorf("лид run1 после -run 1 = %+v, хочу пересчитанного", leads)
	}

	// Без флага: последний прогон (2, пустой) — exit 0, лидов не трогает.
	stderr.Reset()
	if code := cmdRecompute(a, &options{}, nil, &stderr); code != 0 {
		t.Fatalf("без флага: код = %d; stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "2") {
		t.Errorf("сводка не про последний прогон: %q", stderr.String())
	}
}

// TestCmdRecomputeNoRuns — прогонов нет: exit 1, «прогонов нет» в stderr.
func TestCmdRecomputeNoRuns(t *testing.T) {
	a := openFixturesApp(t)
	var stderr strings.Builder
	if code := cmdRecompute(a, &options{}, nil, &stderr); code != 1 {
		t.Fatalf("код = %d, ожидалось 1", code)
	}
	if !strings.Contains(stderr.String(), "прогонов нет") {
		t.Errorf("stderr = %q, хочу «прогонов нет»", stderr.String())
	}
}
