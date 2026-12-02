// Package verify — verify-фаза v2 (V2-SPEC §11a): построители query/key для
// site_checks (verify.go), сетевые примитивы DDG Lite и Runner с кэшем/
// бюджетом (sitecheck.go, runner.go — Ф4). Записи кэша — store.
//
// Правила §11a/R1:
//
//	query = "{name} {+7 XXX XXX-XX-XX}" — телефон sortedPhones[0] лида;
//	без телефона query = "{name}";
//	key   = hex(sha256(query)[:16]) — 32 hex-символа.
package verify

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"

	"evanora/parser/v2/internal/normalize"
)

// Query собирает query site_checks по §11a: имя + телефон в формате
// "+7 XXX XXX-XX-XX". Список может прийти сырым (пустые элементы,
// «+7 (843) 291-10-16», «8 …»): сначала Phones(strings.Join(phones, ","))
// — §4, затем sort.Strings; телефон — лексикографический минимум
// нормализованных номеров (sortedPhones[0]; R4 — перестановка телефонов не
// меняет query). Без телефонов — только имя.
func Query(name string, phones []string) string {
	list := normalize.Phones(strings.Join(phones, ","))
	if len(list) == 0 {
		return name
	}
	sort.Strings(list)
	if formatted := FormatPhone(list[0]); formatted != "" {
		return name + " " + formatted
	}
	// Недостижимо после Phones (элементы уже «7XXXXXXXXXX»); guard против
	// хвостового пробела — query остаётся по имени.
	return name
}

// FormatPhone форматирует "7XXXXXXXXXX" в "+7 XXX XXX-XX-XX" (эталон RECON §1:
// «+7 843 291-10-16»). Всё, что не 11 цифр с ведущей «7», — пустая строка.
func FormatPhone(p string) string {
	if len(p) != 11 || p[0] != '7' {
		return ""
	}
	for i := 0; i < len(p); i++ {
		if p[i] < '0' || p[i] > '9' {
			return ""
		}
	}
	return "+7 " + p[1:4] + " " + p[4:7] + "-" + p[7:9] + "-" + p[9:11]
}

// Key — ключ кэша site_checks (R1): hex(sha256(s)[:16]) — 32 hex-символа
// в нижнем регистре. Стабилен по построению.
func Key(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:16])
}
