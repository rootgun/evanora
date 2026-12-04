## Commits
6013b16 feat(v2): match ΓÇö ╤é╨░╨▒╨╗╨╕╤å╨░ ╨╝╨╡╤é╨╛╨┤╨╛╨▓ v1 (RECON ┬º1/┬º6)

## Stat
 parser/v2/internal/match/match.go      | 185 ++++++++++++++++
 parser/v2/internal/match/match_test.go | 384 +++++++++++++++++++++++++++++++++
 2 files changed, 569 insertions(+)

## Diff
diff --git a/parser/v2/internal/match/match.go b/parser/v2/internal/match/match.go
new file mode 100644
index 0000000..410df12
--- /dev/null
+++ b/parser/v2/internal/match/match.go
@@ -0,0 +1,185 @@
+// Package match — матчинг yandex ↔ 2gis: таблица методов v1 (RECON §1/§6)
+// с детерминированным приоритетом V2-SPEC §3. Пакет чистый: потребляет
+// только internal/normalize и internal/store, I/O не выполняет.
+//
+// Таблица методов v1 (метод / статус / уверенность / условие; уверенности —
+// ФАКТ из бинарника v1, хардкодятся намеренно — это не значения score.yaml):
+//
+//	phone           matched    0.98       равен нормализованный телефон
+//	phone+near      matched    0.85       телефон равен, дистанция ≤500 м
+//	phone+far       ambiguous  0.60       телефон равен, дистанция ≤2000 м
+//	coords+name     matched    0.93       ≤coordMeters и Similarity ≥ nameThreshold
+//	coords+weakname has_site   0.84       ≤coordMeters, имена пересекаются по BrandKeys
+//	address+name    has_site   0.95/0.80  адреса равны; 0.95 при Similarity ≥
+//	                                      nameThreshold, иначе 0.80 (weakname)
+//	name+near       ambiguous  0.72       Similarity ≥ nameThreshold, дистанция ≤500 м
+//	(нет пары)      —          0          Method "", Status ""
+//
+// Приоритет методов (V2-SPEC §3): phone > coords+name > coords+weakname >
+// address+name > phone+near > name+near — берётся первый подходящий метод.
+// Рейтинг диспетчера (бриф Task 8) по противоречию RECON §1: при равенстве
+// телефонов phone (0.98, matched) срабатывает первым независимо от дистанции,
+// поэтому phone+near (0.85) и phone+far (0.60) в v2 недостижимы — в данных v1
+// это артефакты иного порядка проверки; строки сохранены в таблице, константах
+// и тестах как «сценарии v1-данных». Пороги coordMeters и nameThreshold —
+// аргументы (config v1: 40 м и 0.8); дистанционные пороги 500/2000 м —
+// константы v1 (RECON §1, ФАКТ).
+package match
+
+import (
+	"strings"
+
+	"evanora/parser/v2/internal/normalize"
+	"evanora/parser/v2/internal/store"
+)
+
+// Уверенности методов (RECON §1, ФАКТ бинарника v1).
+const (
+	ConfPhone           = 0.98 // phone
+	ConfPhoneNear       = 0.85 // phone+near — в v2 недостижим (перекрыт phone)
+	ConfPhoneFar        = 0.60 // phone+far — в v2 недостижим (перекрыт phone)
+	ConfCoordsName      = 0.93 // coords+name
+	ConfCoordsWeakname  = 0.84 // coords+weakname
+	ConfAddressName     = 0.95 // address+name, Similarity ≥ nameThreshold
+	ConfAddressNameWeak = 0.80 // address+name, слабое имя (BrandKeys)
+	ConfNameNear        = 0.72 // name+near
+)
+
+// Дистанционные пороги v1 (RECON §1, ФАКТ): NearMeters — граница name+near;
+// FarMeters принадлежит недостижимой в v2 строке phone+far и сохранён для
+// полноты таблицы v1.
+const (
+	NearMeters = 500.0
+	FarMeters  = 2000.0
+)
+
+// Статусы матчинга (колонка status в matches, RECON §1).
+const (
+	StatusMatched   = "matched"
+	StatusHasSite   = "has_site"
+	StatusAmbiguous = "ambiguous"
+)
+
+// Имена методов (колонка method в matches, RECON §1).
+const (
+	MethodPhone          = "phone"
+	MethodPhoneNear      = "phone+near" // в v2 недостижим (перекрыт phone)
+	MethodPhoneFar       = "phone+far"  // в v2 недостижим (перекрыт phone)
+	MethodCoordsName     = "coords+name"
+	MethodCoordsWeakname = "coords+weakname"
+	MethodAddressName    = "address+name"
+	MethodNameNear       = "name+near"
+)
+
+// BrandKeys — 28 слов-ключей бренда из бинарника v1 (RECON §6, дословно):
+// сначала русские, затем английские; используются для слабого сравнения
+// имён (weakname).
+var BrandKeys = []string{
+	"салон", "студия", "центр", "клиника", "барбершоп", "медицинский",
+	"красоты", "красота", "сервис", "кабинет", "мастерская", "школа",
+	"магазин", "компания", "сеть", "филиал",
+	"beauty", "studio", "salon", "clinic", "center", "barbershop",
+	"barber", "spa", "medical", "service", "group", "company",
+}
+
+// Result — итог сравнения пары организаций; попадает в store.Match для
+// записи в matches. Нулевое значение («нет пары») — Method "", Status "",
+// Confidence 0.
+type Result struct {
+	Confidence float64
+	Method     string
+	Status     string
+}
+
+// Score сравнивает две организации и возвращает первый подходящий метод по
+// приоритету V2-SPEC §3: phone > coords+name > coords+weakname >
+// address+name > (phone+near, phone+far — перекрыты phone) > name+near.
+// coordMeters — порог точных координат (config matching.coord_meters, v1: 40),
+// nameThreshold — порог Similarity имён (matching.name_threshold, v1: 0.8);
+// дистанционная и именная границы включительные (≤ и ≥).
+func Score(a, b store.Org, coordMeters int, nameThreshold float64) Result {
+	if phonesEqual(a, b) {
+		// Равенство нормализованных телефонов — метод phone (0.98,
+		// matched) при любой дистанции; строки phone+near/phone+far
+		// таблицы v1 при этом перекрыты (см. доккомментарий пакета).
+		return Result{Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched}
+	}
+
+	nameA, nameB := nameOf(a), nameOf(b)
+	sim := normalize.Similarity(nameA, nameB)
+	strong := sim >= nameThreshold
+	weak := sharesBrandKey(nameA, nameB)
+	dist := normalize.DistanceMeters(a.Lat, a.Lon, b.Lat, b.Lon)
+
+	switch {
+	case dist <= float64(coordMeters) && strong:
+		return Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched}
+	case dist <= float64(coordMeters) && weak:
+		return Result{Confidence: ConfCoordsWeakname, Method: MethodCoordsWeakname, Status: StatusHasSite}
+	case addressOf(a) != "" && addressOf(a) == addressOf(b) && (strong || weak):
+		// address+name: адреса равны и имена совпадают сильно (Similarity
+		// ≥ порога → 0.95) или слабо (общий brandKey → 0.80).
+		if strong {
+			return Result{Confidence: ConfAddressName, Method: MethodAddressName, Status: StatusHasSite}
+		}
+		return Result{Confidence: ConfAddressNameWeak, Method: MethodAddressName, Status: StatusHasSite}
+	case dist <= NearMeters && strong:
+		return Result{Confidence: ConfNameNear, Method: MethodNameNear, Status: StatusAmbiguous}
+	}
+	return Result{} // пары нет
+}
+
+// nameOf возвращает нормализованное имя: поле NameNorm, а при пустом —
+// normalize.Name (поля могут прийти без преднормализации).
+func nameOf(o store.Org) string {
+	if o.NameNorm != "" {
+		return o.NameNorm
+	}
+	return normalize.Name(o.Name)
+}
+
+// addressOf — нормализованный адрес: поле AddressNorm, а при пустом —
+// normalize.Address.
+func addressOf(o store.Org) string {
+	if o.AddressNorm != "" {
+		return o.AddressNorm
+	}
+	return normalize.Address(o.Address)
+}
+
+// phonesEqual сообщает, что у организаций есть общий непустой нормализованный
+// телефон. Элементы Org.Phones (в БД — JSON-массив, RECON §1) могут прийти в
+// любом формате, поэтому прогоняются через normalize.Phones (Phone на каждое
+// значение, разделитель — запятая).
+func phonesEqual(a, b store.Org) bool {
+	setA := phoneSet(a.Phones)
+	if len(setA) == 0 {
+		return false
+	}
+	for _, v := range normalize.Phones(strings.Join(b.Phones, ",")) {
+		if _, ok := setA[v]; ok {
+			return true
+		}
+	}
+	return false
+}
+
+// phoneSet собирает множество непустых нормализованных телефонов списка.
+func phoneSet(raw []string) map[string]struct{} {
+	set := make(map[string]struct{}, len(raw))
+	for _, v := range normalize.Phones(strings.Join(raw, ",")) {
+		set[v] = struct{}{}
+	}
+	return set
+}
+
+// sharesBrandKey — слабое сравнение имён (weakname, RECON §6): в обоих
+// нормализованных именах встречается одно и то же слово-ключ из BrandKeys.
+func sharesBrandKey(nameA, nameB string) bool {
+	for _, key := range BrandKeys {
+		if strings.Contains(nameA, key) && strings.Contains(nameB, key) {
+			return true
+		}
+	}
+	return false
+}
diff --git a/parser/v2/internal/match/match_test.go b/parser/v2/internal/match/match_test.go
new file mode 100644
index 0000000..1caeaec
--- /dev/null
+++ b/parser/v2/internal/match/match_test.go
@@ -0,0 +1,384 @@
+package match
+
+import (
+	"math"
+	"testing"
+
+	"evanora/parser/v2/internal/normalize"
+	"evanora/parser/v2/internal/store"
+)
+
+// latDelta — смещение широты в градусах, дающее по меридиану дистанцию
+// meters в метрах (радиус Земли 6371000 м — как в формуле хаверсина
+// normalize.DistanceMeters).
+func latDelta(meters float64) float64 {
+	return meters / 6371000 * 180 / math.Pi
+}
+
+// org строит организацию с преднормализованными именем и адресом — как их
+// заполняет пайплайн v2 (столбцы name_norm/address_norm).
+func org(name, address string, lat, lon float64, phones []string) store.Org {
+	return store.Org{
+		Name:        name,
+		NameNorm:    normalize.Name(name),
+		Address:     address,
+		AddressNorm: normalize.Address(address),
+		Lat:         lat,
+		Lon:         lon,
+		Phones:      phones,
+	}
+}
+
+// TestScoreTable — таблица методов v1 (RECON §1) по одной строке, приоритет
+// V2-SPEC §3, пороги по умолчанию из config v1: coord_meters=40,
+// name_threshold=0.8.
+func TestScoreTable(t *testing.T) {
+	const (
+		coordMeters   = 40
+		nameThreshold = 0.8
+	)
+	base := [2]float64{55.79, 49.13} // Казань
+
+	tests := []struct {
+		name string
+		a, b store.Org
+		want Result
+	}{
+		{
+			// Строка phone: равен нормализованный телефон — matched 0.98
+			// при любой дистанции (здесь 2500 м, имена/адреса разные).
+			name: "phone: равный телефон, 2500 м — matched 0.98",
+			a:    org("Шоколад", "ул. Баумана, 1", base[0], base[1], []string{"79001234567"}),
+			b:    org("Шоколадка", "ул. Пушкина, 7", base[0]+latDelta(2500), base[1], []string{"+7 (900) 123-45-67"}),
+			want: Result{Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched},
+		},
+		{
+			// Строка coords+name: ≤40 м и Similarity ≥ порога — matched 0.93.
+			name: "coords+name: одна точка, одинаковые имена",
+			a:    org("Барбершоп Топ Ган", "ул. Баумана, 1", base[0], base[1], nil),
+			b:    org("Барбершоп Топ Ган", "ул. Пушкина, 7", base[0], base[1], nil),
+			want: Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched},
+		},
+		{
+			// Строка coords+weakname: ≤40 м, имена слабые (общий brandKey
+			// «салон», Similarity 6/11 ≈ 0.55 < 0.8) — has_site 0.84.
+			name: "coords+weakname: одна точка, общий brandKey",
+			a:    org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], nil),
+			b:    org("Салон Борис", "ул. Пушкина, 7", base[0], base[1], nil),
+			want: Result{Confidence: ConfCoordsWeakname, Method: MethodCoordsWeakname, Status: StatusHasSite},
+		},
+		{
+			// Строка address+name (сильное имя): адреса равны, Similarity 1
+			// ≥ порога, координаты далеко — has_site 0.95.
+			name: "address+name: равный адрес, сильное имя — 0.95",
+			a:    org("Студия Флора", "ул. Баумана, 1", base[0], base[1], nil),
+			b:    org("Студия Флора", "ул. Баумана, 1", base[0]+latDelta(2500), base[1], nil),
+			want: Result{Confidence: ConfAddressName, Method: MethodAddressName, Status: StatusHasSite},
+		},
+		{
+			// Строка address+name (слабое имя): адреса равны, имена слабые
+			// (общий brandKey, Similarity < 0.8) — has_site 0.80.
+			name: "address+name: равный адрес, слабое имя — 0.80",
+			a:    org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], nil),
+			b:    org("Салон Борис", "ул. Баумана, 1", base[0]+latDelta(2500), base[1], nil),
+			want: Result{Confidence: ConfAddressNameWeak, Method: MethodAddressName, Status: StatusHasSite},
+		},
+		{
+			// Строка name+near: Similarity ≥ порога, 300 м (>40, ≤500),
+			// адреса разные — ambiguous 0.72.
+			name: "name+near: сильное имя, 300 м — ambiguous 0.72",
+			a:    org("Студия Флора", "ул. Баумана, 1", base[0], base[1], nil),
+			b:    org("Студия Флора", "ул. Пушкина, 7", base[0]+latDelta(300), base[1], nil),
+			want: Result{Confidence: ConfNameNear, Method: MethodNameNear, Status: StatusAmbiguous},
+		},
+		{
+			// Строка «нет пары»: имена без brandKey и с Similarity < 0.8,
+			// адреса разные, 2500 м — Method "", Status "", Confidence 0.
+			name: "нет пары: ничего не подходит",
+			a:    org("Флорис", "ул. Баумана, 1", base[0], base[1], nil),
+			b:    org("Флора", "ул. Пушкина, 7", base[0]+latDelta(2500), base[1], nil),
+			want: Result{},
+		},
+		// Сценарии v1-данных (RECON §1): в v1 существовали строки
+		// phone+near (0.85, ≤500 м) и phone+far (0.60, ≤2000 м) при равном
+		// телефоне. По приоритету V2-SPEC §3 телефон (0.98, matched)
+		// срабатывает первым, поэтому в v2 эти методы недостижимы —
+		// Score возвращает phone независимо от дистанции (рейтинг
+		// диспетчера, бриф Task 8).
+		{
+			name: "v1-сценарий phone+near: равный телефон, 300 м → перекрыт phone",
+			a:    org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], []string{"79001234567"}),
+			b:    org("Салон Алиса", "ул. Баумана, 1", base[0]+latDelta(300), base[1], []string{"89001234567"}),
+			want: Result{Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched},
+		},
+		{
+			name: "v1-сценарий phone+far: равный телефон, 1500 м → перекрыт phone",
+			a:    org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], []string{"79001234567"}),
+			b:    org("Салон Борис", "ул. Пушкина, 7", base[0]+latDelta(1500), base[1], []string{"79001234567"}),
+			want: Result{Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched},
+		},
+	}
+	for _, tt := range tests {
+		t.Run(tt.name, func(t *testing.T) {
+			got := Score(tt.a, tt.b, coordMeters, nameThreshold)
+			if got != tt.want {
+				t.Errorf("Score = %+v, ожидалось %+v", got, tt.want)
+			}
+		})
+	}
+}
+
+// TestScoreDistanceBoundaries — границы дистанции coords-методов (порог
+// включительный: ≤ coordMeters), падение в слабые/нижние методы и то, что
+// порог coordMeters берётся из аргумента, а не из кода.
+func TestScoreDistanceBoundaries(t *testing.T) {
+	const nameThreshold = 0.8
+	base := [2]float64{55.79, 49.13}
+	identical := "Барбершоп Топ Ган"
+
+	tests := []struct {
+		name        string
+		a, b        store.Org
+		coordMeters int
+		want        Result
+	}{
+		{
+			// Ровно coordMeters — граница включительная → coords+name.
+			name:        "ровно 40 м — coords+name",
+			a:           org(identical, "ул. Баумана, 1", base[0], base[1], nil),
+			b:           org(identical, "ул. Пушкина, 7", base[0]+latDelta(40), base[1], nil),
+			coordMeters: 40,
+			want:        Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched},
+		},
+		{
+			// coordMeters+0.1 — вне coords-порога; сильное имя падает в
+			// name+near (≤500 м).
+			name:        "40.1 м, сильное имя — name+near",
+			a:           org(identical, "ул. Баумана, 1", base[0], base[1], nil),
+			b:           org(identical, "ул. Пушкина, 7", base[0]+latDelta(40.1), base[1], nil),
+			coordMeters: 40,
+			want:        Result{Confidence: ConfNameNear, Method: MethodNameNear, Status: StatusAmbiguous},
+		},
+		{
+			// coordMeters+0.1 со слабым именем — coords+weakname
+			// недостижим (дистанция вне порога), пары нет: адреса разные,
+			// name+near требует сильного имени.
+			name:        "40.1 м, слабое имя без сильного — нет пары",
+			a:           org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], nil),
+			b:           org("Салон Борис", "ул. Пушкина, 7", base[0]+latDelta(40.1), base[1], nil),
+			coordMeters: 40,
+			want:        Result{},
+		},
+		{
+			// coordMeters — аргумент: при пороге 100 дистанция 99.9 м всё
+			// ещё coords+name.
+			name:        "coordMeters=100: 99.9 м — coords+name",
+			a:           org(identical, "ул. Баумана, 1", base[0], base[1], nil),
+			b:           org(identical, "ул. Пушкина, 7", base[0]+latDelta(99.9), base[1], nil),
+			coordMeters: 100,
+			want:        Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched},
+		},
+		{
+			// coordMeters — аргумент: при пороге 10 дистанция 40 м уже
+			// вне coords-порога (сильное имя, разные адреса → name+near).
+			name:        "coordMeters=10: 40 м — name+near",
+			a:           org(identical, "ул. Баумана, 1", base[0], base[1], nil),
+			b:           org(identical, "ул. Пушкина, 7", base[0]+latDelta(40), base[1], nil),
+			coordMeters: 10,
+			want:        Result{Confidence: ConfNameNear, Method: MethodNameNear, Status: StatusAmbiguous},
+		},
+		{
+			// Ровно 500 м — граница name+near включительная.
+			name:        "ровно 500 м, сильное имя — name+near",
+			a:           org(identical, "ул. Баумана, 1", base[0], base[1], nil),
+			b:           org(identical, "ул. Пушкина, 7", base[0]+latDelta(500), base[1], nil),
+			coordMeters: 40,
+			want:        Result{Confidence: ConfNameNear, Method: MethodNameNear, Status: StatusAmbiguous},
+		},
+		{
+			// 500.1 м — вне name+near, при разных адресах пары нет.
+			name:        "500.1 м, сильное имя — нет пары",
+			a:           org(identical, "ул. Баумана, 1", base[0], base[1], nil),
+			b:           org(identical, "ул. Пушкина, 7", base[0]+latDelta(500.1), base[1], nil),
+			coordMeters: 40,
+			want:        Result{},
+		},
+		{
+			// Равный телефон и 2500 м (>2000 м — строка в RECON §1 даже
+			// не описана): приоритет §3 ставит phone первым, дистанция не
+			// влияет.
+			name:        "2500 м, равный телефон — phone",
+			a:           org(identical, "ул. Баумана, 1", base[0], base[1], []string{"79001234567"}),
+			b:           org(identical, "ул. Пушкина, 7", base[0]+latDelta(2500), base[1], []string{"79001234567"}),
+			coordMeters: 40,
+			want:        Result{Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched},
+		},
+	}
+	for _, tt := range tests {
+		t.Run(tt.name, func(t *testing.T) {
+			got := Score(tt.a, tt.b, tt.coordMeters, nameThreshold)
+			if got != tt.want {
+				t.Errorf("Score = %+v, ожидалось %+v", got, tt.want)
+			}
+		})
+	}
+}
+
+// TestScoreNameThresholdBoundary — граница Similarity включительная
+// (≥ nameThreshold): пара имён «флора»/«флорб» даёт ровно 1-1/5 = 0.8
+// Левенштейна по рунам. Порог, вычисленный той же функцией normalize.Similarity,
+// проходит; следующий за ним double — уже нет. Weakname при Similarity ниже
+// порога уводит в coords+weakname (падение в слабые).
+func TestScoreNameThresholdBoundary(t *testing.T) {
+	base := [2]float64{55.79, 49.13}
+	sim := normalize.Similarity("флора", "флорб") // ровно 0.8
+
+	tests := []struct {
+		name          string
+		a, b          store.Org
+		nameThreshold float64
+		want          Result
+	}{
+		{
+			name:          "Similarity == nameThreshold — coords+name",
+			a:             org("Флора", "ул. Баумана, 1", base[0], base[1], nil),
+			b:             org("Флорб", "ул. Пушкина, 7", base[0], base[1], nil),
+			nameThreshold: sim,
+			want:          Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched},
+		},
+		{
+			name:          "Similarity < nameThreshold на один ulp — нет coords+name",
+			a:             org("Флора", "ул. Баумана, 1", base[0], base[1], nil),
+			b:             org("Флорб", "ул. Пушкина, 7", base[0], base[1], nil),
+			nameThreshold: math.Nextafter(sim, math.Inf(1)),
+			want:          Result{}, // без brandKey и адреса пары нет
+		},
+		{
+			name:          "Similarity ниже порога с общим brandKey — coords+weakname",
+			a:             org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], nil),
+			b:             org("Салон Борис", "ул. Пушкина, 7", base[0], base[1], nil),
+			nameThreshold: 0.8, // 6/11 ≈ 0.55 < 0.8
+			want:          Result{Confidence: ConfCoordsWeakname, Method: MethodCoordsWeakname, Status: StatusHasSite},
+		},
+	}
+	for _, tt := range tests {
+		t.Run(tt.name, func(t *testing.T) {
+			got := Score(tt.a, tt.b, 40, tt.nameThreshold)
+			if got != tt.want {
+				t.Errorf("Score = %+v, ожидалось %+v", got, tt.want)
+			}
+		})
+	}
+}
+
+// TestScoreNormalizesRawFields — поля без преднормализации: Score сам
+// вызывает normalize.Name/normalize.Address, если NameNorm/AddressNorm пусты.
+func TestScoreNormalizesRawFields(t *testing.T) {
+	a := store.Org{Name: `Салон «Алиса»`, Address: "ул. Баумана, 1", Lat: 55.79, Lon: 49.13}
+	b := store.Org{Name: "Салон Алиса", Address: "Баумана 1", Lat: 55.79, Lon: 49.13}
+	want := Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched}
+	if got := Score(a, b, 40, 0.8); got != want {
+		t.Errorf("Score = %+v, ожидалось %+v", got, want)
+	}
+}
+
+// TestScorePhoneNormalization — телефоны сравниваются после normalize.Phone:
+// «8-900…» и «+7 (900)…» дают один номер.
+func TestScorePhoneNormalization(t *testing.T) {
+	base := [2]float64{55.79, 49.13}
+	a := org("Флорис", "ул. Баумана, 1", base[0], base[1], []string{"8-900-123-45-67"})
+	b := org("Флора", "ул. Пушкина, 7", base[0]+latDelta(2500), base[1], []string{"+7 (900) 123-45-67"})
+	want := Result{Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched}
+	if got := Score(a, b, 40, 0.8); got != want {
+		t.Errorf("Score = %+v, ожидалось %+v", got, want)
+	}
+}
+
+// TestScoreEmptyPhones — пустые/некорректные телефоны не дают метода phone:
+// пара определяется остальными методами (здесь — coords+name).
+func TestScoreEmptyPhones(t *testing.T) {
+	base := [2]float64{55.79, 49.13}
+	a := org("Барбершоп Топ Ган", "ул. Баумана, 1", base[0], base[1], []string{""})
+	b := org("Барбершоп Топ Ган", "ул. Пушкина, 7", base[0], base[1], []string{"abc"})
+	want := Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched}
+	if got := Score(a, b, 40, 0.8); got != want {
+		t.Errorf("Score = %+v, ожидалось %+v", got, want)
+	}
+}
+
+// TestScoreAddressEmptyGuard — пустые адреса (после нормализации) не дают
+// address+name, даже если «равны» (оба пустые).
+func TestScoreAddressEmptyGuard(t *testing.T) {
+	base := [2]float64{55.79, 49.13}
+	a := org("Флорис", "", base[0], base[1], nil)
+	b := org("Флора", "", base[0]+latDelta(2500), base[1], nil)
+	if got := Score(a, b, 40, 0.8); got != (Result{}) {
+		t.Errorf("Score = %+v, ожидался нулевой Result", got)
+	}
+}
+
+// TestScoreSymmetric — Score симметричен: перестановка аргументов не меняет
+// результат (все условия таблицы симметричны).
+func TestScoreSymmetric(t *testing.T) {
+	base := [2]float64{55.79, 49.13}
+	a := org("Салон Алиса", "ул. Баумана, 1", base[0], base[1], []string{"79001234567"})
+	b := org("Салон Борис", "ул. Пушкина, 7", base[0]+latDelta(300), base[1], []string{"8-900-123-45-67"})
+	if x, y := Score(a, b, 40, 0.8), Score(b, a, 40, 0.8); x != y {
+		t.Errorf("Score несимметричен: %+v != %+v", x, y)
+	}
+}
+
+// TestV1Constants — константы уверенности, порогов и имён методов — ФАКТ
+// бинарника v1 (RECON §1/§6), хардкод намеренный (это не score.yaml).
+func TestV1Constants(t *testing.T) {
+	conf := []struct {
+		name string
+		got  float64
+		want float64
+	}{
+		{"phone", ConfPhone, 0.98},
+		{"phone+near", ConfPhoneNear, 0.85},
+		{"phone+far", ConfPhoneFar, 0.60},
+		{"coords+name", ConfCoordsName, 0.93},
+		{"coords+weakname", ConfCoordsWeakname, 0.84},
+		{"address+name", ConfAddressName, 0.95},
+		{"address+name weak", ConfAddressNameWeak, 0.80},
+		{"name+near", ConfNameNear, 0.72},
+	}
+	for _, c := range conf {
+		if c.got != c.want {
+			t.Errorf("%s: confidence %v, ожидалось %v", c.name, c.got, c.want)
+		}
+	}
+	if MethodPhone != "phone" || MethodPhoneNear != "phone+near" ||
+		MethodPhoneFar != "phone+far" || MethodCoordsName != "coords+name" ||
+		MethodCoordsWeakname != "coords+weakname" || MethodAddressName != "address+name" ||
+		MethodNameNear != "name+near" {
+		t.Error("имена методов отличаются от таблицы RECON §1")
+	}
+	if StatusMatched != "matched" || StatusHasSite != "has_site" || StatusAmbiguous != "ambiguous" {
+		t.Error("статусы отличаются от RECON §1")
+	}
+	if NearMeters != 500 || FarMeters != 2000 {
+		t.Errorf("пороги дистанции v1: %v/%v, ожидалось 500/2000", NearMeters, FarMeters)
+	}
+}
+
+// TestBrandKeys — 28 слов из RECON §6 дословно.
+func TestBrandKeys(t *testing.T) {
+	want := []string{
+		"салон", "студия", "центр", "клиника", "барбершоп", "медицинский",
+		"красоты", "красота", "сервис", "кабинет", "мастерская", "школа",
+		"магазин", "компания", "сеть", "филиал",
+		"beauty", "studio", "salon", "clinic", "center", "barbershop",
+		"barber", "spa", "medical", "service", "group", "company",
+	}
+	if len(BrandKeys) != len(want) {
+		t.Fatalf("len(BrandKeys) = %d, ожидалось %d", len(BrandKeys), len(want))
+	}
+	for i, w := range want {
+		if BrandKeys[i] != w {
+			t.Errorf("BrandKeys[%d] = %q, ожидалось %q", i, BrandKeys[i], w)
+		}
+	}
+}

