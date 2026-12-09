package store

import (
	"database/sql"
	"math"
	"path/filepath"
	"testing"
	"time"
)

func demoDay(t *testing.T) time.Time {
	t.Helper()
	d, err := ParseDate("2026-12-03")
	if err != nil {
		t.Fatal(err)
	}
	if d.Weekday() != time.Thursday {
		t.Fatalf("3 декабря 2026 должно быть четвергом, получилось %s", d.Weekday())
	}
	return d
}

func testDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "planer.db")
	db, err := OpenDB(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, path
}

func openDemo(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "planer.db")
	db, err := OpenAsOf(path, demoDay(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, path
}

func count(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func titles(items []TaskItem) []string {
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = item.Title
	}
	return out
}

func hasTitle(items []TaskItem, title string) (TaskItem, bool) {
	for _, item := range items {
		if item.Title == title {
			return item, true
		}
	}
	return TaskItem{}, false
}

func TestHolidays(t *testing.T) {
	seen := map[string]bool{}
	for _, h := range Holidays() {
		if h.Name == "" || seen[h.Date] {
			t.Fatalf("плохой праздник %+v", h)
		}
		seen[h.Date] = true
	}
	checks := map[string]time.Weekday{
		"2026-03-08": time.Sunday,
		"2026-05-09": time.Saturday,
		"2026-01-09": time.Friday,
		"2026-12-31": time.Thursday,
		"2026-12-03": time.Thursday,
	}
	for date, weekday := range checks {
		d, err := ParseDate(date)
		if err != nil {
			t.Fatal(err)
		}
		if d.Weekday() != weekday {
			t.Fatalf("%s: хотели %s, получили %s", date, weekday, d.Weekday())
		}
	}
	if HolidayOn(mustDate(t, "2026-01-07")) != "Рождество Христово" {
		t.Fatal("7 января")
	}
	if HolidayOn(mustDate(t, "2026-12-31")) == "" {
		t.Fatal("31 декабря должно быть выходным")
	}
	if HolidayOn(mustDate(t, "2026-03-09")) == "" || HolidayOn(mustDate(t, "2026-05-11")) == "" {
		t.Fatal("переносы марта и мая")
	}
	if HolidayOn(demoDay(t)) != "" {
		t.Fatal("3 декабря не праздник")
	}
	if !IsWeekend(mustDate(t, "2026-12-05")) || IsWeekend(demoDay(t)) {
		t.Fatal("выходные")
	}
}

func mustDate(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestMoneyRounding(t *testing.T) {
	kop, err := ParseRubles(10.10)
	if err != nil || kop != 1010 {
		t.Fatalf("10.10 → %d %v", kop, err)
	}
	kop, err = ParseRubles(12.34)
	if err != nil || kop != 1234 {
		t.Fatalf("12.34 → %d %v", kop, err)
	}
	if _, err := ParseRubles(0); err == nil {
		t.Fatal("ноль")
	}
	if limitForWarning(71500) <= 71500 {
		t.Fatal("лимит должен быть выше трат")
	}
	spent := int64(71500)
	limit := limitForWarning(spent)
	warn, over := warns(spent, limit)
	if !warn || over {
		t.Fatalf("warn=%v over=%v limit=%d", warn, over, limit)
	}
}

func TestSeedAndToday(t *testing.T) {
	day := demoDay(t)
	db, path := openDemo(t)
	if count(t, db, `SELECT COUNT(*) FROM subjects`) != 4 {
		t.Fatal("предметы")
	}
	if count(t, db, `SELECT COUNT(*) FROM tasks`) != 13 {
		t.Fatal("задачи")
	}
	if count(t, db, `SELECT COUNT(*) FROM assignments`) != 7 {
		t.Fatal("задания")
	}
	if count(t, db, `SELECT COUNT(*) FROM budgets`) != 3 {
		t.Fatal("бюджеты")
	}

	today, err := LoadToday(db, day)
	if err != nil {
		t.Fatal(err)
	}
	if today.Weekday != "четверг" || today.Weekend || today.Holiday != "" {
		t.Fatalf("шапка %+v", today)
	}
	want := []string{
		"Повторить 10 слов по английскому",
		"Лекция: базы данных",
		"Практика, аудитория 314",
		"Спортзал",
		"Купить бумагу для принтера",
	}
	if got := titles(today.Tasks); !same(got, want) {
		t.Fatalf("задачи на сегодня: %v", got)
	}
	words, ok := hasTitle(today.Tasks, "Повторить 10 слов по английскому")
	if !ok || words.Done || words.Recurrence != "daily" {
		t.Fatalf("слова: %+v", words)
	}

	if len(today.Assignments) != 4 {
		t.Fatalf("на сегодня %d заданий", len(today.Assignments))
	}
	if !today.Assignments[0].Overdue || today.Assignments[0].Title != "Ответить преподавателю по ОС" {
		t.Fatalf("первое задание %+v", today.Assignments[0])
	}
	if today.Assignments[3].DeadlineDate != offset(day, 3) {
		t.Fatalf("последнее в окне %+v", today.Assignments[3])
	}

	soon, err := ListAssignments(db, day, "soon")
	if err != nil {
		t.Fatal(err)
	}
	if len(soon) != 5 {
		t.Fatalf("скоро сдать: %d", len(soon))
	}
	all, err := ListAssignments(db, day, "all")
	if err != nil || len(all) != 7 {
		t.Fatalf("все задания: %d %v", len(all), err)
	}

	yest, err := ListTasksOn(db, day.AddDate(0, 0, -1))
	if err != nil {
		t.Fatal(err)
	}
	report, ok := hasTitle(yest, "Отправить отчёт старосте")
	if !ok || report.Done {
		t.Fatal("отчёт старосте")
	}
	osTask, ok := hasTitle(yest, "Пара: операционные системы")
	if !ok || !osTask.Done {
		t.Fatal("пара ОС")
	}
	wordsY, ok := hasTitle(yest, "Повторить 10 слов по английскому")
	if !ok || !wordsY.Done {
		t.Fatal("слова вчера")
	}

	sunday := prevSunday(day)
	sunTasks, err := ListTasksOn(db, sunday)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := hasTitle(sunTasks, "Разобрать траты за неделю"); !ok || len(sunTasks) != 1 {
		t.Fatalf("воскресенье: %v", titles(sunTasks))
	}
	nextSun, err := ListTasksOn(db, sunday.AddDate(0, 0, 7))
	if err != nil {
		t.Fatal(err)
	}
	if len(nextSun) != 2 {
		t.Fatalf("следующее воскресенье: %v", titles(nextSun))
	}
	thu, err := ListTasksOn(db, day)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := hasTitle(thu, "Разобрать траты за неделю"); ok {
		t.Fatal("еженедельная задача попала на четверг")
	}

	sum, err := LoadSummary(db, "2026-12")
	if err != nil {
		t.Fatal(err)
	}
	var transport, food SummaryLine
	for _, line := range sum.Lines {
		switch line.Name {
		case "Транспорт":
			transport = line
		case "Еда":
			food = line
		}
	}
	if !transport.Warn || transport.Over || transport.Limit <= transport.Amount || transport.Amount <= 0 {
		t.Fatalf("транспорт %+v", transport)
	}
	if food.Warn || food.Amount <= 0 || food.Limit != 12000 {
		t.Fatalf("еда %+v", food)
	}
	if math.Abs(sum.Income-800) > 0.01 || math.Abs(sum.Expense-2545) > 0.01 {
		t.Fatalf("итог декабрь доходы %.2f расходы %.2f", sum.Income, sum.Expense)
	}

	var stipend int64
	if err := db.QueryRow(`SELECT amount_kop FROM transactions WHERE note = 'Стипендия'`).Scan(&stipend); err != nil || stipend != 450000 {
		t.Fatalf("стипендия %d %v", stipend, err)
	}

	db.Close()
	db, err = OpenAsOf(path, day)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if count(t, db, `SELECT COUNT(*) FROM subjects`) != 4 {
		t.Fatal("повторный запуск продублировал предметы")
	}
	if _, err := SaveTask(db, TaskInput{
		Title: "Купить хлеб", DueDate: DateString(day), Priority: "low", Recurrence: "none",
	}); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = OpenAsOf(path, day)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if count(t, db, `SELECT COUNT(*) FROM tasks`) != 14 {
		t.Fatal("своя задача пропала")
	}
}

func TestUserDataNotReplaced(t *testing.T) {
	db, _ := testDB(t)
	if _, err := SaveSubject(db, SubjectInput{Name: "Черчение", Teacher: "Ильин О. Р.", Color: "#3d6b8a"}); err != nil {
		t.Fatal(err)
	}
	if err := SeedIfEmpty(db, demoDay(t)); err != nil {
		t.Fatal(err)
	}
	subs, err := ListSubjects(db)
	if err != nil || len(subs) != 1 || subs[0].Name != "Черчение" {
		t.Fatalf("%+v %v", subs, err)
	}
}

func TestRecurrenceAndMove(t *testing.T) {
	db, _ := testDB(t)
	day := demoDay(t)
	saved, err := SaveTask(db, TaskInput{
		Title: "Зарядка", DueDate: DateString(day), DueTime: "07:30", Priority: "low", Recurrence: "daily",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := SetTaskDone(db, saved.ID, DateString(day), true); err != nil {
		t.Fatal(err)
	}
	today, err := ListTasksOn(db, day)
	if err != nil || len(today) != 1 || !today[0].Done {
		t.Fatalf("сегодня %+v %v", today, err)
	}
	next, err := ListTasksOn(db, day.AddDate(0, 0, 1))
	if err != nil || len(next) != 1 || next[0].Done {
		t.Fatalf("завтра %+v %v", next, err)
	}
	if err := SetTaskDone(db, saved.ID, DateString(day), false); err != nil {
		t.Fatal(err)
	}
	today, _ = ListTasksOn(db, day)
	if today[0].Done {
		t.Fatal("снятие отметки")
	}

	moved, err := SaveTask(db, TaskInput{
		ID: saved.ID, Title: "Зарядка", DueDate: offset(day, 5), DueTime: "07:30", Priority: "low", Recurrence: "none",
	})
	if err != nil {
		t.Fatal(err)
	}
	if left, _ := ListTasksOn(db, day); len(left) != 0 {
		t.Fatalf("после переноса осталась: %+v", left)
	}
	if arrived, _ := ListTasksOn(db, day.AddDate(0, 0, 5)); len(arrived) != 1 || arrived[0].ID != moved.ID {
		t.Fatalf("не доехала: %+v", arrived)
	}
	if err := SetTaskDone(db, moved.ID, offset(day, 5), true); err != nil {
		t.Fatal(err)
	}
	if err := DeleteTask(db, moved.ID); err != nil {
		t.Fatal(err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM task_done WHERE task_id = ?`, moved.ID); n != 0 {
		t.Fatal("отметки не удалились вместе с задачей")
	}

	if _, err := SaveTask(db, TaskInput{Title: "  ", DueDate: DateString(day), Priority: "normal"}); err == nil {
		t.Fatal("пустое название")
	}
	marks, err := TaskMarks(db, DateString(day), offset(day, 2))
	if err != nil || len(marks) != 0 {
		t.Fatalf("пустые отметки %v %v", marks, err)
	}
}

func TestStudyGuards(t *testing.T) {
	db, _ := testDB(t)
	sub, err := SaveSubject(db, SubjectInput{Name: "Физика", Teacher: "Орлов", Color: "#3d5a80"})
	if err != nil {
		t.Fatal(err)
	}
	item, err := SaveAssignment(db, AssignmentInput{
		SubjectID: sub.ID, Title: "Лабораторная", DeadlineDate: "2026-12-10",
		Priority: "high", Status: "open",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteSubject(db, sub.ID); err == nil {
		t.Fatal("удалили предмет с заданием")
	}
	if err := SetAssignmentStatus(db, item.ID, "done"); err != nil {
		t.Fatal(err)
	}
	if err := DeleteAssignment(db, item.ID); err != nil {
		t.Fatal(err)
	}
	if err := DeleteSubject(db, sub.ID); err != nil {
		t.Fatal(err)
	}
}

func TestBudgetBoundary(t *testing.T) {
	db, _ := testDB(t)
	food, err := SaveCategory(db, CategoryInput{Name: "Еда", Kind: "expense"})
	if err != nil {
		t.Fatal(err)
	}
	job, err := SaveCategory(db, CategoryInput{Name: "Подработка", Kind: "income"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SaveTransaction(db, TransactionInput{
		CategoryID: food.ID, Amount: 640, OccurredOn: "2026-12-02", Note: "Обед",
	}); err != nil {
		t.Fatal(err)
	}
	if err := SaveBudget(db, BudgetInput{CategoryID: food.ID, Month: "2026-12", Limit: 800}); err != nil {
		t.Fatal(err)
	}
	sum, err := LoadSummary(db, "2026-12")
	if err != nil {
		t.Fatal(err)
	}
	if len(sum.Lines) != 1 || !sum.Lines[0].Warn || sum.Lines[0].Over {
		t.Fatalf("80%% %+v", sum.Lines)
	}
	if err := SaveBudget(db, BudgetInput{CategoryID: food.ID, Month: "2026-12", Limit: 801}); err != nil {
		t.Fatal(err)
	}
	sum, _ = LoadSummary(db, "2026-12")
	if sum.Lines[0].Warn || sum.Lines[0].Over {
		t.Fatalf("ниже 80%% %+v", sum.Lines[0])
	}
	if err := SaveBudget(db, BudgetInput{CategoryID: food.ID, Month: "2026-12", Limit: 640}); err != nil {
		t.Fatal(err)
	}
	sum, _ = LoadSummary(db, "2026-12")
	if !sum.Lines[0].Over {
		t.Fatal("лимит исчерпан")
	}
	if err := SaveBudget(db, BudgetInput{CategoryID: food.ID, Month: "2026-12", Limit: 0}); err != nil {
		t.Fatal(err)
	}
	sum, _ = LoadSummary(db, "2026-12")
	if sum.Lines[0].Warn || sum.Lines[0].Limit != 0 {
		t.Fatalf("лимит снят %+v", sum.Lines[0])
	}
	if err := SaveBudget(db, BudgetInput{CategoryID: job.ID, Month: "2026-12", Limit: 1000}); err == nil {
		t.Fatal("лимит на доход")
	}
	if err := DeleteCategory(db, food.ID); err != nil {
		t.Fatal(err)
	}
	if count(t, db, `SELECT COUNT(*) FROM categories WHERE id = ?`, food.ID) != 0 {
		t.Fatal("категория осталась")
	}
	if count(t, db, `SELECT COUNT(*) FROM transactions WHERE category_id = ?`, food.ID) != 0 {
		t.Fatal("операции категории остались")
	}
	tx, err := SaveTransaction(db, TransactionInput{
		CategoryID: job.ID, Amount: 12.5, OccurredOn: "2026-12-03",
	})
	if err != nil {
		t.Fatal(err)
	}
	var kop int64
	if err := db.QueryRow(`SELECT amount_kop FROM transactions WHERE id = ?`, tx.ID).Scan(&kop); err != nil || kop != 1250 {
		t.Fatalf("копейки %d %v", kop, err)
	}
	if err := DeleteTransaction(db, tx.ID); err != nil {
		t.Fatal(err)
	}
	if err := DeleteCategory(db, job.ID); err != nil {
		t.Fatal(err)
	}
}

func TestOpenPathWithSpace(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Application Support")
	path := filepath.Join(dir, "planer.db")
	db, err := OpenAsOf(path, demoDay(t))
	if err != nil {
		t.Fatal(err)
	}
	if count(t, db, `SELECT COUNT(*) FROM subjects`) != 4 {
		t.Fatal("демо в пути с пробелом")
	}
	db.Close()
	db, err = OpenAsOf(path, demoDay(t))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if count(t, db, `SELECT COUNT(*) FROM subjects`) != 4 {
		t.Fatal("повтор")
	}
}

func same(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
