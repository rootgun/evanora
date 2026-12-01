// Package verify — verify-фаза v2 (V2-SPEC §11a): построители query/key для
// site_checks. Пакет чистый: сети (DDG Lite, живость socials — Ф4) здесь нет,
// как и записи кэша (это store).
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
)

// Query собирает query site_checks по §11a: имя + телефон в формате
// "+7 XXX XXX-XX-XX". Телефон — лексикографический минимум списка
// (sortedPhones[0]; R4 — перестановка телефонов не меняет query;
// normalize не нужен — список уже в "7XXXXXXXXXX"). Без телефонов —
// только имя.
func Query(name string, phones []string) string {
	if len(phones) == 0 {
		return name
	}
	sorted := make([]string, len(phones))
	copy(sorted, phones)
	sort.Strings(sorted)
	if formatted := FormatPhone(sorted[0]); formatted != "" {
		return name + " " + formatted
	}
	// Телефон есть, но не в формате 7XXXXXXXXXX — некуда форматировать;
	// не оставляем хвостовой пробел, query остаётся по имени.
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
