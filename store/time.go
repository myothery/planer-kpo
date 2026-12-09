package store

import "time"

func moscow() *time.Location {
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		return time.FixedZone("MSK", 3*60*60)
	}
	return loc
}

func TodayDate() time.Time {
	return dateOnly(time.Now())
}

func dateOnly(t time.Time) time.Time {
	t = t.In(moscow())
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, moscow())
}

func DateString(t time.Time) string {
	return dateOnly(t).Format("2006-01-02")
}

func MonthString(t time.Time) string {
	return dateOnly(t).Format("2006-01")
}

func ParseDate(s string) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01-02", s, moscow())
	if err != nil {
		return time.Time{}, errInvalidDate
	}
	return t, nil
}

func ParseMonth(s string) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01", s, moscow())
	if err != nil {
		return time.Time{}, errInvalidMonth
	}
	return t, nil
}

func civilDays(from, to time.Time) int {
	a := dateOnly(from)
	b := dateOnly(to)
	au := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	bu := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return int(bu.Sub(au).Hours() / 24)
}

func IsWeekend(t time.Time) bool {
	switch dateOnly(t).Weekday() {
	case time.Saturday, time.Sunday:
		return true
	default:
		return false
	}
}

func WeekdayName(t time.Time) string {
	names := [...]string{
		"воскресенье", "понедельник", "вторник", "среда",
		"четверг", "пятница", "суббота",
	}
	return names[dateOnly(t).Weekday()]
}

func stamp(t time.Time) string {
	return t.In(moscow()).Format(time.RFC3339)
}
