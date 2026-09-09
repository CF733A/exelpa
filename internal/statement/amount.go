package statement

import (
	"fmt"
	"strings"
)

// ParseAmount разбирает дробную денежную сумму (разделитель тысяч — пробел
// или неразрывный пробел, разделитель дробной части — запятая или точка) в
// int64 минимальных единиц валюты (x100), без прохода через float64, чтобы
// исключить ошибки округления плавающей точки.
func ParseAmount(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, fmt.Errorf("empty amount")
	}

	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}

	// убрать разделители тысяч: обычный пробел и неразрывный пробел ( )
	s = strings.NewReplacer(" ", "", " ", "").Replace(s)
	if s == "" {
		return 0, fmt.Errorf("invalid amount %q", raw)
	}

	// последняя "," или "." - разделитель дробной части (банки/Excel
	// используют то запятую, то точку); любые более ранние вхождения этих
	// символов - разделители тысяч (например "2,590,921.68" или
	// "292 021,54"), поэтому убираются из целой части
	intPart := s
	fracPart := ""
	if sepIdx := strings.LastIndexAny(s, ",."); sepIdx >= 0 {
		intPart = s[:sepIdx]
		fracPart = s[sepIdx+1:]
	}
	intPart = strings.NewReplacer(",", "", ".", "").Replace(intPart)
	if intPart == "" {
		intPart = "0"
	}
	if !isDigits(intPart) {
		return 0, fmt.Errorf("invalid amount %q: non-digit integer part", raw)
	}
	if fracPart != "" && !isDigits(fracPart) {
		return 0, fmt.Errorf("invalid amount %q: non-digit fractional part", raw)
	}

	switch len(fracPart) {
	case 0:
		fracPart = "00"
	case 1:
		fracPart += "0"
	default:
		fracPart = fracPart[:2]
	}

	var value int64
	for _, r := range intPart + fracPart {
		value = value*10 + int64(r-'0')
	}
	if neg {
		value = -value
	}
	return value, nil
}

// parseAmountOrZero — как ParseAmount, но пустая ячейка (см. IsBlank)
// трактуется как 0: банки по-разному представляют "нет движения по этой
// стороне проводки" - явным нулём (ВТБ пишет "0") либо просто пустой
// ячейкой (Точка), это один и тот же случай "ноль — не ошибка", см.
// требование "Ноль в одной из парных сумм — не ошибка".
func parseAmountOrZero(raw string) (int64, error) {
	if IsBlank(raw) {
		return 0, nil
	}
	return ParseAmount(raw)
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
