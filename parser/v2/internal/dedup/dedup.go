// Package dedup — ключ идемпотентности сущности для дедупликации (R4,
// V2-SPEC §10). Отдельный пакет ради границы: Ф2 зависит только от
// normalize.Fingerprint, других функций дедупликации в Ф2 нет.
package dedup

import "evanora/parser/v2/internal/normalize"

// EntityKey возвращает fingerprint-ключ сущности: normalize.Fingerprint.
// Порядок и формат телефонов на ключ не влияют (R4): первый телефон —
// лексикографический минимум по нормализованным номерам.
func EntityKey(name, address string, phones []string) string {
	return normalize.Fingerprint(name, address, phones)
}
