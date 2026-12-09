package store

import (
	"database/sql"
	"fmt"
	"time"
)

const (
	catFood      = "cat-food"
	catTransport = "cat-transport"
	catCafe      = "cat-cafe"
	catStudy     = "cat-study"
	catPhone     = "cat-phone"
	catStipend   = "cat-stipend"
	catJob       = "cat-job"

	subDB   = "sub-db"
	subOS   = "sub-os"
	subMath = "sub-math"
	subEng  = "sub-eng"
)

// SeedIfEmpty inserts one student week the first time the database is empty.
// Later launches keep whatever the user has changed.
func SeedIfEmpty(db *sql.DB, today time.Time) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var seeded string
	err = tx.QueryRow(`SELECT value FROM meta WHERE key = 'seeded'`).Scan(&seeded)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if seeded == "1" {
		return nil
	}

	var n int
	if err := tx.QueryRow(`
		SELECT
			(SELECT COUNT(*) FROM tasks) +
			(SELECT COUNT(*) FROM subjects) +
			(SELECT COUNT(*) FROM categories) +
			(SELECT COUNT(*) FROM transactions)
	`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		if _, err := tx.Exec(`INSERT INTO meta (key, value) VALUES ('seeded', '1')`); err != nil {
			return err
		}
		return tx.Commit()
	}
	if err := insertDemo(tx, dateOnly(today)); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO meta (key, value) VALUES ('seeded', '1')`); err != nil {
		return err
	}
	return tx.Commit()
}

func insertDemo(tx *sql.Tx, today time.Time) error {
	if err := insertSubjects(tx, today); err != nil {
		return err
	}
	if err := insertAssignments(tx, today); err != nil {
		return err
	}
	if err := insertTasks(tx, today); err != nil {
		return err
	}
	if err := insertMoney(tx, today); err != nil {
		return err
	}
	return nil
}

func atNoon(date string, seq int) string {
	t, err := ParseDate(date)
	if err != nil {
		return stamp(time.Now())
	}
	return t.Add(12*time.Hour + time.Duration(seq)*time.Second).Format(time.RFC3339)
}

func insertSubjects(tx *sql.Tx, today time.Time) error {
	type row struct{ id, name, teacher, color string }
	rows := []row{
		{subDB, "Базы данных", "проф. Соколова И. В.", "#3d6b8a"},
		{subOS, "Операционные системы", "доц. Морозов П. А.", "#6b5b8a"},
		{subMath, "Математический анализ", "доц. Белова Н. С.", "#a85a5a"},
		{subEng, "Английский язык", "ст. преп. Орлова Д. П.", "#1f6f6a"},
	}
	for i, r := range rows {
		if _, err := tx.Exec(`
			INSERT INTO subjects (id, name, teacher, color, created_at) VALUES (?, ?, ?, ?, ?)
		`, r.id, r.name, r.teacher, r.color, atNoon(DateString(today), i)); err != nil {
			return err
		}
	}
	return nil
}

func insertAssignments(tx *sql.Tx, today time.Time) error {
	type row struct {
		id, subject, title, description, date, tod, priority, status string
	}
	rows := []row{
		{"asg-letter", subOS, "Ответить преподавателю по ОС", "Коротко написать, когда сдам конспект.", offset(today, -1), "", "low", "open"},
		{"asg-math", subMath, "Домашняя работа №12: определённые интегралы", "Номера 214–220 из Демидовича. Оформить решения.", offset(today, 1), "23:00", "high", "open"},
		{"asg-index", subDB, "Лабораторная №4: индексы", "Сравнить B-tree и хеш-индекс, приложить план запроса.", offset(today, 2), "18:00", "high", "in_progress"},
		{"asg-essay", subEng, "Эссе My study routine", "180–220 слов про свой учебный день. Сдать в личный кабинет.", offset(today, 3), "23:59", "normal", "open"},
		{"asg-exam", subMath, "Подготовка к контрольной", "Повторить интегралы и пределы.", offset(today, 7), "", "normal", "in_progress"},
		{"asg-chapter", subOS, "Конспект главы про процессы", "Глава 3 Таненбаума, четыре-пять страниц своими словами.", offset(today, 8), "", "normal", "open"},
		{"asg-norm", subDB, "Лабораторная №3: нормализация", "Нормальные формы. Уже сдано.", offset(today, -6), "18:00", "normal", "done"},
	}
	for i, r := range rows {
		created := atNoon(r.date, i)
		if _, err := tx.Exec(`
			INSERT INTO assignments (
				id, subject_id, title, description, deadline_date, deadline_time,
				priority, status, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, r.id, r.subject, r.title, r.description, r.date, nullTime(r.tod), r.priority, r.status, created, created); err != nil {
			return err
		}
	}
	return nil
}

func insertTasks(tx *sql.Tx, today time.Time) error {
	type row struct {
		id, title, date, tod, priority, recurrence string
	}
	sunday := DateString(prevSunday(today))
	rows := []row{
		{"task-seminar", "Семинар по математическому анализу", offset(today, -2), "10:00", "normal", "none"},
		{"task-notes", "Разобрать конспект по базам данных", offset(today, -2), "19:00", "high", "none"},
		{"task-os", "Пара: операционные системы", offset(today, -1), "09:30", "normal", "none"},
		{"task-report", "Отправить отчёт старосте", offset(today, -1), "", "low", "none"},
		{"task-lecture", "Лекция: базы данных", offset(today, 0), "09:00", "normal", "none"},
		{"task-practice", "Практика, аудитория 314", offset(today, 0), "13:40", "normal", "none"},
		{"task-gym", "Спортзал", offset(today, 0), "18:30", "low", "none"},
		{"task-paper", "Купить бумагу для принтера", offset(today, 0), "", "normal", "none"},
		{"task-consult", "Консультация по математике", offset(today, 1), "11:00", "high", "none"},
		{"task-draft", "Черновик эссе по английскому", offset(today, 1), "16:00", "normal", "none"},
		{"task-library", "Библиотека: взять Таненбаума", offset(today, 2), "12:00", "low", "none"},
		{"task-words", "Повторить 10 слов по английскому", offset(today, -2), "08:00", "low", "daily"},
		{"task-money", "Разобрать траты за неделю", sunday, "18:00", "normal", "weekly"},
	}
	for i, r := range rows {
		created := atNoon(r.date, i)
		if _, err := tx.Exec(`
			INSERT INTO tasks (id, title, due_date, due_time, priority, recurrence, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, r.id, r.title, r.date, nullTime(r.tod), r.priority, r.recurrence, created, created); err != nil {
			return err
		}
	}
	for _, date := range []string{offset(today, -2), offset(today, -1)} {
		if _, err := tx.Exec(`INSERT INTO task_done (task_id, on_date) VALUES ('task-words', ?)`, date); err != nil {
			return err
		}
	}
	for _, id := range []string{"task-seminar", "task-notes"} {
		if _, err := tx.Exec(`INSERT INTO task_done (task_id, on_date) VALUES (?, ?)`, id, offset(today, -2)); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO task_done (task_id, on_date) VALUES ('task-os', ?)`, offset(today, -1)); err != nil {
		return err
	}
	return nil
}

func insertMoney(tx *sql.Tx, today time.Time) error {
	cats := []struct{ id, name, kind, color string }{
		{catFood, "Еда", "expense", "#c47b4a"},
		{catTransport, "Транспорт", "expense", "#3d6b8a"},
		{catCafe, "Кафе", "expense", "#a85a5a"},
		{catStudy, "Учёба", "expense", "#6b5b8a"},
		{catPhone, "Связь", "expense", "#5a7a62"},
		{catStipend, "Стипендия", "income", "#1f6f6a"},
		{catJob, "Подработка", "income", "#8a7340"},
	}
	for i, c := range cats {
		if _, err := tx.Exec(`
			INSERT INTO categories (id, name, kind, color, created_at) VALUES (?, ?, ?, ?, ?)
		`, c.id, c.name, c.kind, c.color, atNoon(DateString(today), i)); err != nil {
			return err
		}
	}

	year, month := previousMonth(today)
	prev := []struct {
		day  int
		cat  string
		rub  float64
		note string
	}{
		{2, catTransport, 75, "Метро"},
		{3, catFood, 350, "Столовая"},
		{4, catFood, 1480, "Пятёрочка"},
		{5, catTransport, 75, "Метро"},
		{6, catCafe, 260, "Кофейня у корпуса"},
		{7, catTransport, 75, "Метро"},
		{8, catPhone, 450, "МТС"},
		{9, catFood, 420, "Столовая"},
		{10, catStipend, 4500, "Стипендия"},
		{11, catTransport, 75, "Метро"},
		{12, catFood, 1320, "Магнит"},
		{13, catCafe, 310, "Чай и булочка"},
		{14, catStudy, 180, "Распечатка методички"},
		{16, catTransport, 75, "Метро"},
		{17, catFood, 380, "Столовая"},
		{18, catJob, 3000, "Конспект для первого курса"},
		{19, catTransport, 75, "Метро"},
		{20, catFood, 1760, "Продукты на неделю"},
		{21, catCafe, 290, "Капучино"},
		{23, catTransport, 75, "Метро"},
		{24, catStudy, 890, "Таненбаум, букинист"},
		{25, catFood, 360, "Столовая"},
		{27, catTransport, 75, "Метро"},
		{28, catJob, 3000, "Помощь с презентацией"},
		{28, catFood, 980, "Пятёрочка"},
	}
	seq := 0
	for _, row := range prev {
		if err := insertTx(tx, row.cat, ymd(year, month, row.day), row.rub, row.note, seq); err != nil {
			return err
		}
		seq++
	}

	first := ymd(today.Year(), today.Month(), 1)
	if err := insertTx(tx, catJob, first, 800, "Вернули долг за распечатку", seq); err != nil {
		return err
	}
	seq++
	if today.Day() > 1 {
		if err := insertTx(tx, catFood, first, 1180, "Пятёрочка", seq); err != nil {
			return err
		}
		seq++
	}
	for d := 1; d <= today.Day(); d++ {
		if err := insertTx(tx, catTransport, ymd(today.Year(), today.Month(), d), 75, "Метро", seq); err != nil {
			return err
		}
		seq++
	}
	if err := insertTx(tx, catTransport, DateString(today), 490, "Такси, опоздал на пару", seq); err != nil {
		return err
	}
	seq++
	if err := insertTx(tx, catFood, DateString(today), 380, "Столовая в главном корпусе", seq); err != nil {
		return err
	}
	seq++
	if err := insertTx(tx, catCafe, DateString(today), 270, "Капучино перед парой", seq); err != nil {
		return err
	}

	var spent int64
	if err := tx.QueryRow(`
		SELECT COALESCE(SUM(amount_kop), 0)
		FROM transactions
		WHERE category_id = ? AND substr(occurred_on, 1, 7) = ?
	`, catTransport, MonthString(today)).Scan(&spent); err != nil {
		return err
	}
	limit := limitForWarning(spent)
	if limit <= 0 {
		return fmt.Errorf("не удалось посчитать лимит транспорта")
	}
	monthKey := MonthString(today)
	budgets := []struct {
		cat string
		kop int64
	}{
		{catFood, 12000 * 100},
		{catTransport, limit},
		{catCafe, 3000 * 100},
	}
	for _, b := range budgets {
		if _, err := tx.Exec(`
			INSERT INTO budgets (category_id, month, limit_kop) VALUES (?, ?, ?)
		`, b.cat, monthKey, b.kop); err != nil {
			return err
		}
	}
	return nil
}

func insertTx(tx *sql.Tx, category, date string, rub float64, note string, seq int) error {
	kop, err := ParseRubles(rub)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`
		INSERT INTO transactions (id, category_id, amount_kop, occurred_on, note, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, fmt.Sprintf("tx-%03d", seq+1), category, kop, date, note, atNoon(date, seq))
	return err
}

func offset(today time.Time, days int) string {
	return DateString(today.AddDate(0, 0, days))
}

func prevSunday(today time.Time) time.Time {
	today = dateOnly(today)
	return today.AddDate(0, 0, -int(today.Weekday()))
}

func previousMonth(today time.Time) (int, time.Month) {
	first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, moscow())
	prev := first.AddDate(0, -1, 0)
	return prev.Year(), prev.Month()
}

func ymd(year int, month time.Month, day int) string {
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, moscow()).Day()
	if day > last {
		day = last
	}
	if day < 1 {
		day = 1
	}
	return DateString(time.Date(year, month, day, 0, 0, 0, 0, moscow()))
}
