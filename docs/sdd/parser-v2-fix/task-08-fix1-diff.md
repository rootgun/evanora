## Commits
7fda902 fix(v2): match ΓÇö guard ╨┐╤â╤ü╤é╤ï╤à ╨╕╨╝╤æ╨╜ (╤Ç╨╡╨▓╤î╤Ä Task 8)

## Stat
 parser/v2/internal/match/match.go      | 12 +++++++++++-
 parser/v2/internal/match/match_test.go | 30 ++++++++++++++++++++++++++++++
 2 files changed, 41 insertions(+), 1 deletion(-)

## Diff
diff --git a/parser/v2/internal/match/match.go b/parser/v2/internal/match/match.go
index 410df12..5e6c763 100644
--- a/parser/v2/internal/match/match.go
+++ b/parser/v2/internal/match/match.go
@@ -6,21 +6,23 @@
 // ФАКТ из бинарника v1, хардкодятся намеренно — это не значения score.yaml):
 //
 //	phone           matched    0.98       равен нормализованный телефон
 //	phone+near      matched    0.85       телефон равен, дистанция ≤500 м
 //	phone+far       ambiguous  0.60       телефон равен, дистанция ≤2000 м
 //	coords+name     matched    0.93       ≤coordMeters и Similarity ≥ nameThreshold
 //	coords+weakname has_site   0.84       ≤coordMeters, имена пересекаются по BrandKeys
 //	address+name    has_site   0.95/0.80  адреса равны; 0.95 при Similarity ≥
 //	                                      nameThreshold, иначе 0.80 (weakname)
 //	name+near       ambiguous  0.72       Similarity ≥ nameThreshold, дистанция ≤500 м
-//	(нет пары)      —          0          Method "", Status ""
+//	(нет пары)      —          0          Method "", Status "" — в том числе
+//	                                      пустое нормализованное имя любой из
+//	                                      сторон (guard вырожденных записей)
 //
 // Приоритет методов (V2-SPEC §3): phone > coords+name > coords+weakname >
 // address+name > phone+near > name+near — берётся первый подходящий метод.
 // Рейтинг диспетчера (бриф Task 8) по противоречию RECON §1: при равенстве
 // телефонов phone (0.98, matched) срабатывает первым независимо от дистанции,
 // поэтому phone+near (0.85) и phone+far (0.60) в v2 недостижимы — в данных v1
 // это артефакты иного порядка проверки; строки сохранены в таблице, константах
 // и тестах как «сценарии v1-данных». Пороги coordMeters и nameThreshold —
 // аргументы (config v1: 40 м и 0.8); дистанционные пороги 500/2000 м —
 // константы v1 (RECON §1, ФАКТ).
@@ -99,20 +101,28 @@ type Result struct {
 // дистанционная и именная границы включительные (≤ и ≥).
 func Score(a, b store.Org, coordMeters int, nameThreshold float64) Result {
 	if phonesEqual(a, b) {
 		// Равенство нормализованных телефонов — метод phone (0.98,
 		// matched) при любой дистанции; строки phone+near/phone+far
 		// таблицы v1 при этом перекрыты (см. доккомментарий пакета).
 		return Result{Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched}
 	}
 
 	nameA, nameB := nameOf(a), nameOf(b)
+	// Guard вырожденных записей: пустое нормализованное имя любой из
+	// сторон не даёт имя-зависимых методов — иначе Similarity("", "") == 1
+	// (задокументировано в normalize) давал ложные coords+name/name+near
+	// для безымянных пар (ревью Task 8, Critical). Phone-ветка выше —
+	// равенство телефонов от имён не зависит.
+	if nameA == "" || nameB == "" {
+		return Result{}
+	}
 	sim := normalize.Similarity(nameA, nameB)
 	strong := sim >= nameThreshold
 	weak := sharesBrandKey(nameA, nameB)
 	dist := normalize.DistanceMeters(a.Lat, a.Lon, b.Lat, b.Lon)
 
 	switch {
 	case dist <= float64(coordMeters) && strong:
 		return Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched}
 	case dist <= float64(coordMeters) && weak:
 		return Result{Confidence: ConfCoordsWeakname, Method: MethodCoordsWeakname, Status: StatusHasSite}
diff --git a/parser/v2/internal/match/match_test.go b/parser/v2/internal/match/match_test.go
index 1caeaec..9620593 100644
--- a/parser/v2/internal/match/match_test.go
+++ b/parser/v2/internal/match/match_test.go
@@ -310,20 +310,50 @@ func TestScoreEmptyPhones(t *testing.T) {
 // address+name, даже если «равны» (оба пустые).
 func TestScoreAddressEmptyGuard(t *testing.T) {
 	base := [2]float64{55.79, 49.13}
 	a := org("Флорис", "", base[0], base[1], nil)
 	b := org("Флора", "", base[0]+latDelta(2500), base[1], nil)
 	if got := Score(a, b, 40, 0.8); got != (Result{}) {
 		t.Errorf("Score = %+v, ожидался нулевой Result", got)
 	}
 }
 
+// TestScoreEmptyNamesGuard — guard вырожденных записей: пустое нормализован-
+// ное имя любой из сторон не даёт имя-зависимых методов. Без guard они
+// появлялись из-за Similarity("", "") == 1 (задокументировано в normalize)
+// и DistanceMeters(0,0,0,0) == 0: Score(Org{}, Org{}) давал ложный
+// coords+name 0.93 (ревью Task 8, Critical).
+func TestScoreEmptyNamesGuard(t *testing.T) {
+	base := [2]float64{55.79, 49.13}
+
+	// Две пустые Org: без guard — coords+name 0.93/matched.
+	if got := Score(store.Org{}, store.Org{}, 40, 0.8); got != (Result{}) {
+		t.Errorf("Score(Org{}, Org{}) = %+v, ожидался нулевой Result", got)
+	}
+
+	// Две безымянные Org на ~300 м: без guard — name+near 0.72/ambiguous.
+	a := store.Org{Name: "   ", Address: "ул. Баумана, 1", Lat: base[0], Lon: base[1]}
+	b := store.Org{Name: "«»", Address: "ул. Пушкина, 7", Lat: base[0] + latDelta(300), Lon: base[1]}
+	if got := Score(a, b, 40, 0.8); got != (Result{}) {
+		t.Errorf("Score(безымянные, 300 м) = %+v, ожидался нулевой Result", got)
+	}
+
+	// Равный телефон при пустых именах — phone-ветка выше guard'а и имён
+	// не касается: phone 0.98/matched сохраняется.
+	ph := []string{"79001234567"}
+	if got := Score(store.Org{Phones: ph}, store.Org{Phones: []string{"8-900-123-45-67"}}, 40, 0.8); got != (Result{
+		Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched,
+	}) {
+		t.Errorf("Score(пустые имена, равный телефон) = %+v, ожидался phone", got)
+	}
+}
+
 // TestScoreSymmetric — Score симметричен: перестановка аргументов не меняет
 // результат (все условия таблицы симметричны).
 func TestScoreSymmetric(t *testing.T) {
 	base := [2]float64{55.79, 49.13}
 	a := org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], []string{"79001234567"})
 	b := org("Салон Борис", "ул. Пушкина, 7", base[0]+latDelta(300), base[1], []string{"8-900-123-45-67"})
 	if x, y := Score(a, b, 40, 0.8), Score(b, a, 40, 0.8); x != y {
 		t.Errorf("Score несимметричен: %+v != %+v", x, y)
 	}
 }

