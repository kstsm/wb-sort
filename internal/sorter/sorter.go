package sorter

import (
	"sort"
	"strconv"
	"strings"
)

// Config определяет параметры сортировки.
type Config struct {
	Column       int
	Numeric      bool
	Reverse      bool
	Unique       bool
	Month        bool
	IgnoreBlanks bool
	CheckSorted  bool
	Human        bool
}

// Sort выполняет стабильную сортировку строк в соответствии с переданной
// конфигурацией. При активном флаге Unique удаляет соседние дубликаты.
func Sort(lines []string, cfg Config) []string {
	lessFunc := func(i, j int) bool {
		return less(lines[i], lines[j], cfg)
	}

	sort.SliceStable(lines, lessFunc)

	if cfg.Unique {
		lines = uniqueAdjacent(lines)
	}

	return lines
}

// IsSorted проверяет, отсортирован ли срез строк согласно конфигурации.
func IsSorted(lines []string, cfg Config) bool {
	for i := 0; i < len(lines)-1; i++ {
		if less(lines[i+1], lines[i], cfg) {
			return false
		}
	}

	return true
}

// getKey извлекает ключ сортировки из строки с учётом колонки и флагов.
func getKey(line string, cfg Config) string {
	fields := strings.Split(line, "\t")
	var key string
	if cfg.Column > 0 && cfg.Column <= len(fields) {
		key = fields[cfg.Column-1]
	} else {
		key = line
	}
	if cfg.IgnoreBlanks {
		key = strings.TrimRight(key, " \t")
	}

	return key
}

// uniqueAdjacent удаляет подряд идущие дубликаты строк.
func uniqueAdjacent(lines []string) []string {
	if len(lines) == 0 {
		return lines
	}
	result := make([]string, 0, len(lines))
	last := lines[0]
	result = append(result, last)
	for i := 1; i < len(lines); i++ {
		if lines[i] != last {
			last = lines[i]
			result = append(result, last)
		}
	}

	return result
}

// less сравнивает две строки с учётом активных флагов конфигурации.
func less(aLine, bLine string, cfg Config) bool {
	a := getKey(aLine, cfg)
	b := getKey(bLine, cfg)

	if cfg.Numeric {
		aNum, aOk := parseNumber(a)
		bNum, bOk := parseNumber(b)
		switch {
		case aOk && bOk:
			if cfg.Reverse {
				return aNum > bNum
			}
			return aNum < bNum
		case aOk && !bOk:
			return !cfg.Reverse
		case !aOk && bOk:
			return cfg.Reverse
		default:
			if cfg.Reverse {
				return b < a
			}
			return a < b
		}
	}

	if cfg.Human {
		aNum, aOk := parseHumanSafe(a)
		bNum, bOk := parseHumanSafe(b)
		switch {
		case aOk && bOk:
			if cfg.Reverse {
				return aNum > bNum
			}
			return aNum < bNum
		case aOk && !bOk:
			return !cfg.Reverse
		case !aOk && bOk:
			return cfg.Reverse
		default:
			if cfg.Reverse {
				return b < a
			}
			return a < b
		}
	}

	if cfg.Month {
		am, aOk := monthIndex(a)
		bm, bOk := monthIndex(b)
		if aOk && bOk {
			if cfg.Reverse {
				return am > bm
			}
			return am < bm
		}
		if aOk && !bOk {
			return !cfg.Reverse
		}
		if !aOk && bOk {
			return cfg.Reverse
		}
	}

	if cfg.Reverse {
		return b < a
	}

	return a < b
}

// parseNumber пытается распарсить число из строки в формате float64.
func parseNumber(s string) (float64, bool) {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, false
	}

	return f, true
}

// parseHumanSafe парсит "человекочитаемые" размеры (K/M/G/T и KB/MB/GB/TB)
// в байты по основанию 1024. Возвращает значение и признак успешного парсинга.
func parseHumanSafe(s string) (float64, bool) {
	if s == "" {
		return 0, false
	}
	s = strings.TrimSpace(s)
	lower := strings.ToLower(s)
	mult := 1.0
	switch {
	case strings.HasSuffix(lower, "kb"):
		mult = 1024
		lower = strings.TrimSuffix(lower, "kb")
	case strings.HasSuffix(lower, "mb"):
		mult = 1024 * 1024
		lower = strings.TrimSuffix(lower, "mb")
	case strings.HasSuffix(lower, "gb"):
		mult = 1024 * 1024 * 1024
		lower = strings.TrimSuffix(lower, "gb")
	case strings.HasSuffix(lower, "tb"):
		mult = 1024 * 1024 * 1024 * 1024
		lower = strings.TrimSuffix(lower, "tb")
	case strings.HasSuffix(lower, "k"):
		mult = 1024
		lower = strings.TrimSuffix(lower, "k")
	case strings.HasSuffix(lower, "m"):
		mult = 1024 * 1024
		lower = strings.TrimSuffix(lower, "m")
	case strings.HasSuffix(lower, "g"):
		mult = 1024 * 1024 * 1024
		lower = strings.TrimSuffix(lower, "g")
	case strings.HasSuffix(lower, "t"):
		mult = 1024 * 1024 * 1024 * 1024
		lower = strings.TrimSuffix(lower, "t")
	}
	numStr := strings.TrimSpace(lower)
	f, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return 0, false
	}

	return f * mult, true
}

// monthIndex возвращает порядковый номер месяца по его имени (короткому или полному).
// Регистр символов игнорируется. В случае нераспознавания возвращает (0, false).
func monthIndex(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	normalized := strings.ToLower(strings.TrimSpace(s))
	short := map[string]int{
		"jan": 1, "feb": 2, "mar": 3, "apr": 4,
		"may": 5, "jun": 6, "jul": 7, "aug": 8,
		"sep": 9, "oct": 10, "nov": 11, "dec": 12,
	}
	if v, ok := short[normalized]; ok {
		return v, true
	}
	full := map[string]int{
		"january": 1, "february": 2, "march": 3, "april": 4,
		"may": 5, "june": 6, "july": 7, "august": 8,
		"september": 9, "october": 10, "november": 11, "december": 12,
	}
	if v, ok := full[normalized]; ok {
		return v, true
	}

	return 0, false
}
