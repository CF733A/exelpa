// Package bankalias holds the canonical bank-name catalog: a dictionary of
// known spellings/aliases mapped to a single canonical name per bank, shared
// by owner import (canonicalization) and startup seeding of the banks table.
package bankalias

import "strings"

// алиасы банков
var aliases = map[string]string{
	"т-банк":        "Т-Банк",
	"тинькофф":      "Т-Банк",
	"тинькофф банк": "Т-Банк",
	"tbank":         "Т-Банк",
	"t-bank":        "Т-Банк",
	"tinkoff":       "Т-Банк",
	"tinkoff bank":  "Т-Банк",

	"точка":      "Точка",
	"точка банк": "Точка",
	"tochka":     "Точка",

	"сбербанк": "Сбербанк",
	"сбер":     "Сбербанк",
	"sberbank": "Сбербанк",
	"sber":     "Сбербанк",

	"втб": "ВТБ",
	"vtb": "ВТБ",

	"альфа-банк": "Альфа-Банк",
	"альфа банк": "Альфа-Банк",
	"альфабанк":  "Альфа-Банк",
	"alfa-bank":  "Альфа-Банк",
	"alfa bank":  "Альфа-Банк",
	"alfabank":   "Альфа-Банк",

	"газпромбанк": "Газпромбанк",
	"gazprombank": "Газпромбанк",

	"россельхозбанк": "Россельхозбанк",
	"рсхб":           "Россельхозбанк",
	"rshb":           "Россельхозбанк",

	"открытие": "Открытие",
	"otkritie": "Открытие",
	"otkrytie": "Открытие",

	"росбанк": "Росбанк",
	"rosbank": "Росбанк",

	"совкомбанк": "Совкомбанк",
	"sovcombank": "Совкомбанк",

	"райффайзенбанк": "Райффайзенбанк",
	"райффайзен":     "Райффайзенбанк",
	"raiffeisen":     "Райффайзенбанк",
	"raiffeisenbank": "Райффайзенбанк",

	"почта банк":  "Почта Банк",
	"почтабанк":   "Почта Банк",
	"pochta bank": "Почта Банк",
	"pochtabank":  "Почта Банк",
}

// Normalize приводит название банка к каноническому виду по словарю алиасов;
// при отсутствии совпадения возвращает исходное название с обрезанными пробелами.
func Normalize(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "ё", "е")
	if canonical, ok := aliases[s]; ok {
		return canonical
	}
	return strings.TrimSpace(raw)
}

// CanonicalNames возвращает уникальный список всех канонических названий банков,
// известных системе (используется для предзаполнения справочника при старте).
func CanonicalNames() []string {
	seen := make(map[string]struct{}, len(aliases))
	names := make([]string, 0, len(aliases))
	for _, canonical := range aliases {
		if _, ok := seen[canonical]; ok {
			continue
		}
		seen[canonical] = struct{}{}
		names = append(names, canonical)
	}
	return names
}
