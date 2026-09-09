package statement

import "strings"

// плейсхолдеры, которыми банки подставляют пустое значение
var blankPlaceholders = map[string]struct{}{
	"null": {},
	"n/a":  {},
	"-":    {},
	"—":    {},
}

// IsBlank — значение считается незаполненным, если после обрезки пробельных
// символов оно пусто, состоит только из пробелов/переносов, либо буквально
// (без учёта регистра) равно одному из плейсхолдеров: null, N/A, -, —.
func IsBlank(s string) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return true
	}
	_, isPlaceholder := blankPlaceholders[strings.ToLower(trimmed)]
	return isPlaceholder
}
