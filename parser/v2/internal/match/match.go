// Package match — матчинг yandex ↔ 2gis: таблица методов v1 (RECON §1/§6)
// с детерминированным приоритетом V2-SPEC §3. Пакет чистый: потребляет
// только internal/normalize и internal/store, I/O не выполняет.
//
// Таблица методов v1 (метод / статус / уверенность / условие; уверенности —
// ФАКТ из бинарника v1, хардкодятся намеренно — это не значения score.yaml):
//
//	phone           matched    0.98       равен нормализованный телефон
//	phone+near      matched    0.85       телефон равен, дистанция ≤500 м
//	phone+far       ambiguous  0.60       телефон равен, дистанция ≤2000 м
//	coords+name     matched    0.93       ≤coordMeters и Similarity ≥ nameThreshold
//	coords+weakname has_site   0.84       ≤coordMeters, имена пересекаются по
//	                                      BrandKeys (ключ = целое слово)
//	address+name    has_site   0.95/0.80  адреса равны; 0.95 при Similarity ≥
//	                                      nameThreshold, иначе 0.80 (weakname)
//	name+near       ambiguous  0.72       Similarity ≥ nameThreshold, дистанция ≤500 м
//	(нет пары)      —          0          Method "", Status "" — в том числе
//	                                      пустое нормализованное имя любой из
//	                                      сторон (guard вырожденных записей)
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
package match

import (
	"strings"

	"evanora/parser/v2/internal/normalize"
	"evanora/parser/v2/internal/store"
)

// Уверенности методов (RECON §1, ФАКТ бинарника v1).
const (
	ConfPhone           = 0.98 // phone
	ConfPhoneNear       = 0.85 // phone+near — в v2 недостижим (перекрыт phone)
	ConfPhoneFar        = 0.60 // phone+far — в v2 недостижим (перекрыт phone)
	ConfCoordsName      = 0.93 // coords+name
	ConfCoordsWeakname  = 0.84 // coords+weakname
	ConfAddressName     = 0.95 // address+name, Similarity ≥ nameThreshold
	ConfAddressNameWeak = 0.80 // address+name, слабое имя (BrandKeys)
	ConfNameNear        = 0.72 // name+near
)

// Дистанционные пороги v1 (RECON §1, ФАКТ): NearMeters — граница name+near;
// FarMeters принадлежит недостижимой в v2 строке phone+far и сохранён для
// полноты таблицы v1.
const (
	NearMeters = 500.0
	FarMeters  = 2000.0
)

// Статусы матчинга (колонка status в matches, RECON §1).
const (
	StatusMatched   = "matched"
	StatusHasSite   = "has_site"
	StatusAmbiguous = "ambiguous"
)

// Имена методов (колонка method в matches, RECON §1).
const (
	MethodPhone          = "phone"
	MethodPhoneNear      = "phone+near" // в v2 недостижим (перекрыт phone)
	MethodPhoneFar       = "phone+far"  // в v2 недостижим (перекрыт phone)
	MethodCoordsName     = "coords+name"
	MethodCoordsWeakname = "coords+weakname"
	MethodAddressName    = "address+name"
	MethodNameNear       = "name+near"
)

// BrandKeys — 28 слов-ключей бренда из бинарника v1 (RECON §6, дословно):
// сначала русские, затем английские; используются для слабого сравнения
// имён (weakname).
var BrandKeys = []string{
	"салон", "студия", "центр", "клиника", "барбершоп", "медицинский",
	"красоты", "красота", "сервис", "кабинет", "мастерская", "школа",
	"магазин", "компания", "сеть", "филиал",
	"beauty", "studio", "salon", "clinic", "center", "barbershop",
	"barber", "spa", "medical", "service", "group", "company",
}

// Result — итог сравнения пары организаций; попадает в store.Match для
// записи в matches. Нулевое значение («нет пары») — Method "", Status "",
// Confidence 0.
type Result struct {
	Confidence float64
	Method     string
	Status     string
}

// Score сравнивает две организации и возвращает первый подходящий метод по
// приоритету V2-SPEC §3: phone > coords+name > coords+weakname >
// address+name > (phone+near, phone+far — перекрыты phone) > name+near.
// coordMeters — порог точных координат (config matching.coord_meters, v1: 40),
// nameThreshold — порог Similarity имён (matching.name_threshold, v1: 0.8);
// дистанционная и именная границы включительные (≤ и ≥).
//
// Минор M6 (ревью Ф2): точка (0,0) в схеме orgs — «координат нет» (lat/lon
// REAL DEFAULT 0), поэтому дистанционные методы coords+name, coords+weakname
// и name+near требуют валидные координаты ОБЕИХ сторон; phone и address+name
// от координат не зависят и guard-ом не режутся.
func Score(a, b store.Org, coordMeters int, nameThreshold float64) Result {
	if phonesEqual(a, b) {
		// Равенство нормализованных телефонов — метод phone (0.98,
		// matched) при любой дистанции; строки phone+near/phone+far
		// таблицы v1 при этом перекрыты (см. доккомментарий пакета).
		return Result{Confidence: ConfPhone, Method: MethodPhone, Status: StatusMatched}
	}

	nameA, nameB := nameOf(a), nameOf(b)
	// Guard вырожденных записей: пустое нормализованное имя любой из
	// сторон не даёт имя-зависимых методов — иначе Similarity("", "") == 1
	// (задокументировано в normalize) давал ложные coords+name/name+near
	// для безымянных пар (ревью Task 8, Critical). Phone-ветка выше —
	// равенство телефонов от имён не зависит.
	if nameA == "" || nameB == "" {
		return Result{}
	}
	sim := normalize.Similarity(nameA, nameB)
	strong := sim >= nameThreshold
	weak := sharesBrandKey(nameA, nameB)
	// Guard координат (минор M6): (0,0) — «координат нет», дистанция такой
	// пары бессмысленна (DistanceMeters(0,0,0,0) == 0 ≤ порога давал ложный
	// coords+name). Дистанционные методы требуют валидных координат обеих
	// сторон; без них дистанция вообще не вычисляется.
	coordsOK := validCoords(a) && validCoords(b)
	var dist float64
	if coordsOK {
		dist = normalize.DistanceMeters(a.Lat, a.Lon, b.Lat, b.Lon)
	}

	switch {
	case coordsOK && dist <= float64(coordMeters) && strong:
		return Result{Confidence: ConfCoordsName, Method: MethodCoordsName, Status: StatusMatched}
	case coordsOK && dist <= float64(coordMeters) && weak:
		return Result{Confidence: ConfCoordsWeakname, Method: MethodCoordsWeakname, Status: StatusHasSite}
	case addressOf(a) != "" && addressOf(a) == addressOf(b) && (strong || weak):
		// address+name: адреса равны и имена совпадают сильно (Similarity
		// ≥ порога → 0.95) или слабо (общий brandKey → 0.80).
		if strong {
			return Result{Confidence: ConfAddressName, Method: MethodAddressName, Status: StatusHasSite}
		}
		return Result{Confidence: ConfAddressNameWeak, Method: MethodAddressName, Status: StatusHasSite}
	case coordsOK && dist <= NearMeters && strong:
		return Result{Confidence: ConfNameNear, Method: MethodNameNear, Status: StatusAmbiguous}
	}
	return Result{} // пары нет
}

// validCoords сообщает, что координаты заданы: в схеме orgs lat/lon REAL
// DEFAULT 0, поэтому точка (0,0) означает «координат нет» (минор M6).
func validCoords(o store.Org) bool {
	return !(o.Lat == 0 && o.Lon == 0)
}

// nameOf возвращает нормализованное имя: поле NameNorm, а при пустом —
// normalize.Name (поля могут прийти без преднормализации).
func nameOf(o store.Org) string {
	if o.NameNorm != "" {
		return o.NameNorm
	}
	return normalize.Name(o.Name)
}

// addressOf — нормализованный адрес: поле AddressNorm, а при пустом —
// normalize.Address.
func addressOf(o store.Org) string {
	if o.AddressNorm != "" {
		return o.AddressNorm
	}
	return normalize.Address(o.Address)
}

// phonesEqual сообщает, что у организаций есть общий непустой нормализованный
// телефон. Элементы Org.Phones (в БД — JSON-массив, RECON §1) могут прийти в
// любом формате, поэтому прогоняются через normalize.Phones (Phone на каждое
// значение, разделитель — запятая).
func phonesEqual(a, b store.Org) bool {
	setA := phoneSet(a.Phones)
	if len(setA) == 0 {
		return false
	}
	for _, v := range normalize.Phones(strings.Join(b.Phones, ",")) {
		if _, ok := setA[v]; ok {
			return true
		}
	}
	return false
}

// phoneSet собирает множество непустых нормализованных телефонов списка.
func phoneSet(raw []string) map[string]struct{} {
	set := make(map[string]struct{}, len(raw))
	for _, v := range normalize.Phones(strings.Join(raw, ",")) {
		set[v] = struct{}{}
	}
	return set
}

// sharesBrandKey — слабое сравнение имён (weakname, RECON §6): в обоих
// нормализованных именах есть одно и то же слово-ключ из BrandKeys. Ключ
// сравнивается с ЦЕЛЫМ словом имени (разбиение по пробелам), не с подстрокой —
// иначе «spa» ⊂ «spaghetti» давал ложный weakname (ревью Ф2, минор M5).
func sharesBrandKey(nameA, nameB string) bool {
	wordsA := wordSet(nameA)
	wordsB := wordSet(nameB)
	for _, key := range BrandKeys {
		if _, okA := wordsA[key]; okA {
			if _, okB := wordsB[key]; okB {
				return true
			}
		}
	}
	return false
}

// wordSet собирает множество слов нормализованного имени (разбиение по
// пробелам — strings.Fields).
func wordSet(name string) map[string]struct{} {
	fields := strings.Fields(name)
	set := make(map[string]struct{}, len(fields))
	for _, w := range fields {
		set[w] = struct{}{}
	}
	return set
}
