// Package ownername нормализует свободный текст владельца из банковской
// выписки для сопоставления с записью Owner в БД: отбрасывает стоп-слова
// организационно-правовой формы, приводит регистр, схлопывает пробельные
// символы и делает сравнение независимым от порядка слов.
package ownername

import (
	"sort"
	"strings"
	"unicode"
)

// словарь стоп-слов ОПФ и типовых текстовых меток владельца в выписках
var stopWords = map[string]struct{}{
	"индивидуальный":  {},
	"предприниматель": {},
	"ип":              {},
	"ооо":             {},
	"оао":             {},
	"зао":             {},
	"ао":              {},
	"пао":             {},
	"клиент":          {},
}

// Normalize приводит строку к канонической форме для сравнения: нижний
// регистр, служебные пробельные символы (\n, \xa0, \t и т.п.) и пунктуация
// схлопываются в пробел, слова из словаря стоп-слов отбрасываются, оставшиеся
// слова сортируются (порядок слов не влияет на результат).
func Normalize(raw string) string {
	lower := strings.ToLower(raw)

	var b strings.Builder
	b.Grow(len(lower))
	for _, r := range lower {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		default:
			b.WriteRune(' ')
		}
	}

	words := strings.Fields(b.String())
	kept := make([]string, 0, len(words))
	for _, w := range words {
		if _, isStop := stopWords[w]; isStop {
			continue
		}
		kept = append(kept, w)
	}
	sort.Strings(kept)
	return strings.Join(kept, " ")
}

// Candidate — владелец из БД, с которым сравнивается значение из выписки.
type Candidate struct {
	ID          int
	FirstName   string
	LastName    string
	MiddleName  string
	CompanyName string
}

// normalizedVariants возвращает нормализованные представления кандидата:
// ФИО (если заполнено) и/или название компании (если заполнено) — владелец
// может быть найден совпадением по любому из них.
func (c Candidate) normalizedVariants() []string {
	var variants []string
	if strings.TrimSpace(c.FirstName) != "" || strings.TrimSpace(c.LastName) != "" || strings.TrimSpace(c.MiddleName) != "" {
		full := strings.Join([]string{c.LastName, c.FirstName, c.MiddleName}, " ")
		if v := Normalize(full); v != "" {
			variants = append(variants, v)
		}
	}
	if strings.TrimSpace(c.CompanyName) != "" {
		if v := Normalize(c.CompanyName); v != "" {
			variants = append(variants, v)
		}
	}
	return variants
}

// Match ищет среди candidates владельца, чьё нормализованное ФИО или
// название компании совпадает с нормализованным значением raw. Пустой raw
// никогда не совпадает.
func Match(raw string, candidates []Candidate) (Candidate, bool) {
	target := Normalize(raw)
	if target == "" {
		return Candidate{}, false
	}
	for _, c := range candidates {
		for _, v := range c.normalizedVariants() {
			if v == target {
				return c, true
			}
		}
	}
	return Candidate{}, false
}
