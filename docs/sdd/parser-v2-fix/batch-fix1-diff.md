## Commits
9f30035 fix(v2): score.Load ΓÇö fail-fast ╨▒╨╡╨╖ multiplier/scale (╤Ç╨╡╨▓╤î╤Ä ╨▒╨░╤é╤ç╨░)

## Stat
 parser/v2/internal/score/score.go      | 29 +++++++++++++----------------
 parser/v2/internal/score/score_test.go | 23 +++++++++++++++++++++++
 2 files changed, 36 insertions(+), 16 deletions(-)

## Diff
diff --git a/parser/v2/internal/score/score.go b/parser/v2/internal/score/score.go
index 58a302f..1321270 100644
--- a/parser/v2/internal/score/score.go
+++ b/parser/v2/internal/score/score.go
@@ -39,80 +39,77 @@ type rawSpec struct {
 	} `yaml:"multiplier"`
 	Scale      *float64 `yaml:"scale"`
 	Thresholds struct {
 		Work  *float64 `yaml:"work"`
 		Queue *float64 `yaml:"queue"`
 	} `yaml:"thresholds"`
 	Niches map[string]float64 `yaml:"niches"`
 }
 
 // Load читает score.yaml по пути path и возвращает спецификацию и список
-// предупреждений о неполных секциях (§6: thresholds, features, niches,
-// множитель, scale). Отсутствующий multiplier/scale считается нейтральной 1
-// — с предупреждением; отсутствующие пороги остаются нулями.
+// предупреждений о неполных секциях (§6: thresholds, features, niches).
+// Отсутствующий multiplier.no_own_site или scale — ошибка: подставлять
+// значения из кода запрещено (§6), конфиг неполон.
 func Load(path string) (*Spec, []string, error) {
 	data, err := os.ReadFile(path)
 	if err != nil {
 		return nil, nil, fmt.Errorf("score: чтение %s: %w", path, err)
 	}
 	raw := rawSpec{}
 	if err := yaml.Unmarshal(data, &raw); err != nil {
 		return nil, nil, fmt.Errorf("score: разбор %s: %w", path, err)
 	}
 
 	spec := &Spec{
 		Features:    make(map[string]float64, len(raw.Features)),
 		Niches:      make(map[string]float64, len(raw.Niches)),
 		NichesEmpty: len(raw.Niches) == 0,
 	}
 	for name, f := range raw.Features {
 		if f.Weight != nil {
 			spec.Features[name] = *f.Weight
 		}
 	}
-	spec.Multiplier = 1
-	if raw.Multiplier.NoOwnSite != nil {
-		spec.Multiplier = *raw.Multiplier.NoOwnSite
+	// §6 (R2): ничего не подставляется из кода — multiplier/scale обязаны
+	// быть в score.yaml, иначе конфиг неполон и запуск невозможен (fail-fast).
+	if raw.Multiplier.NoOwnSite == nil {
+		return nil, nil, fmt.Errorf("score: %s: отсутствует multiplier.no_own_site", path)
 	}
-	spec.Scale = 1
-	if raw.Scale != nil {
-		spec.Scale = *raw.Scale
+	spec.Multiplier = *raw.Multiplier.NoOwnSite
+	if raw.Scale == nil {
+		return nil, nil, fmt.Errorf("score: %s: отсутствует scale", path)
 	}
+	spec.Scale = *raw.Scale
 	if raw.Thresholds.Work != nil {
 		spec.Work = *raw.Thresholds.Work
 	}
 	if raw.Thresholds.Queue != nil {
 		spec.Queue = *raw.Thresholds.Queue
 	}
 	for niche, v := range raw.Niches {
 		spec.Niches[niche] = v
 	}
 	return spec, raw.warnings(), nil
 }
 
 // Weight возвращает вес признака по имени; признака нет в features → 0,
 // без ошибки (§6).
 func (s *Spec) Weight(name string) float64 {
 	return s.Features[name]
 }
 
 // warnings перечисляет неполные секции score.yaml (§6: предупреждение
-// при старте; niches — одно предупреждение, не на каждый лид).
+// при старте; niches — одно предупреждение, не на каждый лид). Отсутствие
+// multiplier/scale здесь не перечислено: это ошибка Load, не предупреждение.
 func (r *rawSpec) warnings() []string {
 	var w []string
 	if r.Thresholds.Work == nil || r.Thresholds.Queue == nil {
 		w = append(w, "thresholds: не заданы work/queue — пороги считают 0")
 	}
-	if r.Multiplier.NoOwnSite == nil {
-		w = append(w, "multiplier: не задан no_own_site — множитель считается 1")
-	}
-	if r.Scale == nil {
-		w = append(w, "scale: не задан — итог не масштабируется")
-	}
 	if len(r.Features) == 0 {
 		w = append(w, "features: секция отсутствует или пуста — все веса 0")
 	}
 	if len(r.Niches) == 0 {
 		w = append(w, "niches: секция пуста — признак niche всегда 0")
 	}
 	return w
 }
diff --git a/parser/v2/internal/score/score_test.go b/parser/v2/internal/score/score_test.go
index 418fa15..909c48d 100644
--- a/parser/v2/internal/score/score_test.go
+++ b/parser/v2/internal/score/score_test.go
@@ -111,34 +111,57 @@ niches:
 	}
 }
 
 // TestLoadIncomplete проверяет предупреждения при неполных thresholds и
 // features (§6: предупреждение при старте).
 func TestLoadIncomplete(t *testing.T) {
 	body := `
 features:
   reviews:
     weight: 0.25
+multiplier:
+  no_own_site: 1.15
+scale: 100
 `
 	spec, warnings, err := Load(writeTemp(t, body))
 	if err != nil {
 		t.Fatalf("Load: %v", err)
 	}
 	joined := strings.Join(warnings, "\n")
 	if !strings.Contains(joined, "thresholds") {
 		t.Errorf("в warnings нет предупреждения о thresholds: %q", joined)
 	}
 	if spec.Work != 0 || spec.Queue != 0 {
 		t.Errorf("Work/Queue = %v/%v, ожидалось 0/0 (в файле нет)", spec.Work, spec.Queue)
 	}
 }
 
+// TestLoadMissingMultiplierScale проверяет fail-fast (§6, ревью I1): отсутствие
+// multiplier.no_own_site или scale в score.yaml — ошибка Load, подстановок
+// из кода нет.
+func TestLoadMissingMultiplierScale(t *testing.T) {
+	base := `
+features:
+  reviews:
+    weight: 0.25
+thresholds:
+  work: 60
+  queue: 45
+`
+	if _, _, err := Load(writeTemp(t, base+"scale: 100\n")); err == nil {
+		t.Error("Load без multiplier вернул nil-error, ожидалась ошибка")
+	}
+	if _, _, err := Load(writeTemp(t, base+"multiplier:\n  no_own_site: 1.15\n")); err == nil {
+		t.Error("Load без scale вернул nil-error, ожидалась ошибка")
+	}
+}
+
 // TestLoadErrors проверяет ошибки чтения и разбора score.yaml.
 func TestLoadErrors(t *testing.T) {
 	if _, _, err := Load(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
 		t.Error("Load несуществующего файла вернул nil-error")
 	}
 	bad := filepath.Join(t.TempDir(), "bad.yaml")
 	if err := os.WriteFile(bad, []byte("features: [не закрыт"), 0o600); err != nil {
 		t.Fatal(err)
 	}
 	if _, _, err := Load(bad); err == nil {

