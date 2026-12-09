package store

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
)

var (
	errInvalidDate  = errors.New("Укажите дату")
	errInvalidMonth = errors.New("Укажите месяц")
	colorPattern    = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("id-%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func normTitle(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("Введите название")
	}
	if len([]rune(s)) > 200 {
		return "", errors.New("Название слишком длинное")
	}
	return s, nil
}

func normText(s string, limit int) (string, error) {
	s = strings.TrimSpace(s)
	if len([]rune(s)) > limit {
		return "", errors.New("Текст слишком длинный")
	}
	return s, nil
}

func normPriority(s string) (string, error) {
	switch s {
	case "low", "normal", "high":
		return s, nil
	default:
		return "", errors.New("Выберите приоритет")
	}
}

func normRecurrence(s string) (string, error) {
	switch s {
	case "", "none":
		return "none", nil
	case "daily", "weekly":
		return s, nil
	default:
		return "", errors.New("Неизвестный повтор")
	}
}

func normStatus(s string) (string, error) {
	switch s {
	case "open", "in_progress", "done":
		return s, nil
	default:
		return "", errors.New("Неизвестный статус")
	}
}

func normKind(s string) (string, error) {
	switch s {
	case "income", "expense":
		return s, nil
	default:
		return "", errors.New("Выберите тип категории")
	}
}

func normColor(s string) (string, error) {
	s = strings.TrimSpace(s)
	if !colorPattern.MatchString(s) {
		return "", errors.New("Выберите цвет")
	}
	return strings.ToLower(s), nil
}

func normTime(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	if _, err := time.Parse("15:04", s); err != nil {
		return "", errors.New("Время в формате ЧЧ:ММ")
	}
	return s, nil
}

func nullTime(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func ParseRubles(v float64) (int64, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0, errors.New("Сумма должна быть больше нуля")
	}
	if v > 10_000_000 {
		return 0, errors.New("Слишком большая сумма")
	}
	kop := int64(math.Round(v * 100))
	if kop <= 0 {
		return 0, errors.New("Сумма должна быть больше нуля")
	}
	return kop, nil
}

func rubles(kop int64) float64 {
	return float64(kop) / 100
}

// limitForWarning picks a cap a little above spent: the 80% warning shows,
// and the limit itself is not crossed.
func limitForWarning(spent int64) int64 {
	if spent < 4 {
		return 0
	}
	limit := spent * 100 / 85
	if limit <= spent {
		limit = spent + 1
	}
	for limit > spent && spent*10 < limit*8 {
		limit--
	}
	return limit
}

func warns(amount, limit int64) (warn, over bool) {
	if limit <= 0 {
		return false, false
	}
	return amount*10 >= limit*8, amount >= limit
}
