package store

import "time"

// Holidays are the 2026 Russian non-working days kept inside the app.
// No network calendar is used.
//
// Named holidays come from article 112 of the Labour Code.
// Extra days off:
//   - 9 January and 31 December — Government decree No. 1466 of 24 September 2025
//     (Saturday 3 January → 9 January, Sunday 4 January → 31 December);
//   - 9 March and 11 May — article 112 part 2: a holiday on a weekend moves
//     to the next working day (8 March is a Sunday, 9 May is a Saturday).
var holidays2026 = []Holiday{
	{Date: "2026-01-01", Name: "Новый год"},
	{Date: "2026-01-02", Name: "Новогодние каникулы"},
	{Date: "2026-01-03", Name: "Новогодние каникулы"},
	{Date: "2026-01-04", Name: "Новогодние каникулы"},
	{Date: "2026-01-05", Name: "Новогодние каникулы"},
	{Date: "2026-01-06", Name: "Новогодние каникулы"},
	{Date: "2026-01-07", Name: "Рождество Христово"},
	{Date: "2026-01-08", Name: "Новогодние каникулы"},
	{Date: "2026-01-09", Name: "Выходной, перенос с 3 января"},
	{Date: "2026-02-23", Name: "День защитника Отечества"},
	{Date: "2026-03-08", Name: "Международный женский день"},
	{Date: "2026-03-09", Name: "Выходной, перенос с 8 марта"},
	{Date: "2026-05-01", Name: "Праздник Весны и Труда"},
	{Date: "2026-05-09", Name: "День Победы"},
	{Date: "2026-05-11", Name: "Выходной, перенос с 9 мая"},
	{Date: "2026-06-12", Name: "День России"},
	{Date: "2026-11-04", Name: "День народного единства"},
	{Date: "2026-12-31", Name: "Выходной, перенос с 4 января"},
}

func Holidays() []Holiday {
	out := make([]Holiday, len(holidays2026))
	copy(out, holidays2026)
	return out
}

func HolidayOn(day time.Time) string {
	for _, h := range holidays2026 {
		if h.Date == DateString(day) {
			return h.Name
		}
	}
	return ""
}
