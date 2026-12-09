package store

import (
	"database/sql"
	"errors"
	"sort"
	"time"
)

func occurs(anchor, recurrence string, day time.Time) bool {
	start, err := ParseDate(anchor)
	if err != nil {
		return false
	}
	delta := civilDays(start, day)
	if delta < 0 {
		return false
	}
	switch recurrence {
	case "daily":
		return true
	case "weekly":
		return delta%7 == 0
	default:
		return delta == 0
	}
}

func ListTasksOn(db *sql.DB, day time.Time) ([]TaskItem, error) {
	day = dateOnly(day)
	rows, err := db.Query(`
		SELECT id, title, due_date, COALESCE(due_time, ''), priority, recurrence
		FROM tasks
		WHERE due_date <= ?
	`, DateString(day))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type raw struct {
		item TaskItem
	}
	var found []raw
	for rows.Next() {
		var item TaskItem
		if err := rows.Scan(&item.ID, &item.Title, &item.DueDate, &item.DueTime, &item.Priority, &item.Recurrence); err != nil {
			return nil, err
		}
		if !occurs(item.DueDate, item.Recurrence, day) {
			continue
		}
		item.OnDate = DateString(day)
		found = append(found, raw{item: item})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	done, err := doneSet(db, DateString(day))
	if err != nil {
		return nil, err
	}
	out := make([]TaskItem, 0, len(found))
	for _, row := range found {
		row.item.Done = done[row.item.ID]
		out = append(out, row.item)
	}
	sort.Slice(out, func(i, j int) bool {
		ei, ej := out[i].DueTime == "", out[j].DueTime == ""
		if ei != ej {
			return !ei
		}
		if out[i].DueTime != out[j].DueTime {
			return out[i].DueTime < out[j].DueTime
		}
		return out[i].Title < out[j].Title
	})
	return out, nil
}

func doneSet(db *sql.DB, date string) (map[string]bool, error) {
	rows, err := db.Query(`SELECT task_id FROM task_done WHERE on_date = ?`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func SaveTask(db *sql.DB, in TaskInput) (TaskItem, error) {
	title, err := normTitle(in.Title)
	if err != nil {
		return TaskItem{}, err
	}
	if _, err := ParseDate(in.DueDate); err != nil {
		return TaskItem{}, err
	}
	tod, err := normTime(in.DueTime)
	if err != nil {
		return TaskItem{}, err
	}
	priority, err := normPriority(in.Priority)
	if err != nil {
		return TaskItem{}, err
	}
	recurrence, err := normRecurrence(in.Recurrence)
	if err != nil {
		return TaskItem{}, err
	}
	now := stamp(time.Now())
	id := in.ID
	if id == "" {
		id = newID()
		_, err = db.Exec(`
			INSERT INTO tasks (id, title, due_date, due_time, priority, recurrence, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, id, title, in.DueDate, nullTime(tod), priority, recurrence, now, now)
	} else {
		res, errUpdate := db.Exec(`
			UPDATE tasks
			SET title = ?, due_date = ?, due_time = ?, priority = ?, recurrence = ?, updated_at = ?
			WHERE id = ?
		`, title, in.DueDate, nullTime(tod), priority, recurrence, now, id)
		if errUpdate != nil {
			return TaskItem{}, errUpdate
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return TaskItem{}, errors.New("Задача не найдена")
		}
		err = nil
	}
	if err != nil {
		return TaskItem{}, err
	}
	return taskByID(db, id, in.DueDate)
}

func taskByID(db *sql.DB, id, onDate string) (TaskItem, error) {
	var item TaskItem
	err := db.QueryRow(`
		SELECT id, title, due_date, COALESCE(due_time, ''), priority, recurrence
		FROM tasks WHERE id = ?
	`, id).Scan(&item.ID, &item.Title, &item.DueDate, &item.DueTime, &item.Priority, &item.Recurrence)
	if err == sql.ErrNoRows {
		return TaskItem{}, errors.New("Задача не найдена")
	}
	if err != nil {
		return TaskItem{}, err
	}
	item.OnDate = onDate
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM task_done WHERE task_id = ? AND on_date = ?`, id, onDate).Scan(&n); err != nil {
		return TaskItem{}, err
	}
	item.Done = n > 0
	return item, nil
}

func DeleteTask(db *sql.DB, id string) error {
	res, err := db.Exec(`DELETE FROM tasks WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("Задача не найдена")
	}
	return nil
}

func SetTaskDone(db *sql.DB, id, date string, done bool) error {
	if _, err := ParseDate(date); err != nil {
		return err
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE id = ?`, id).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return errors.New("Задача не найдена")
	}
	if done {
		_, err := db.Exec(`INSERT INTO task_done (task_id, on_date) VALUES (?, ?) ON CONFLICT DO NOTHING`, id, date)
		return err
	}
	_, err := db.Exec(`DELETE FROM task_done WHERE task_id = ? AND on_date = ?`, id, date)
	return err
}

func TaskMarks(db *sql.DB, from, to string) ([]string, error) {
	start, err := ParseDate(from)
	if err != nil {
		return nil, err
	}
	end, err := ParseDate(to)
	if err != nil {
		return nil, err
	}
	if civilDays(start, end) < 0 || civilDays(start, end) > 62 {
		return nil, errors.New("Слишком большой диапазон")
	}
	rows, err := db.Query(`
		SELECT due_date, recurrence FROM tasks WHERE due_date <= ?
	`, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type span struct{ anchor, recurrence string }
	var tasks []span
	for rows.Next() {
		var s span
		if err := rows.Scan(&s.anchor, &s.recurrence); err != nil {
			return nil, err
		}
		tasks = append(tasks, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var marks []string
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		for _, task := range tasks {
			if occurs(task.anchor, task.recurrence, day) {
				marks = append(marks, DateString(day))
				break
			}
		}
	}
	if marks == nil {
		marks = []string{}
	}
	return marks, nil
}

func LoadToday(db *sql.DB, day time.Time) (TodayData, error) {
	day = dateOnly(day)
	tasks, err := ListTasksOn(db, day)
	if err != nil {
		return TodayData{}, err
	}
	assignments, err := listAssignments(db, day, 3)
	if err != nil {
		return TodayData{}, err
	}
	return TodayData{
		Date:        DateString(day),
		Weekday:     WeekdayName(day),
		Holiday:     HolidayOn(day),
		Weekend:     IsWeekend(day),
		Tasks:       tasks,
		Assignments: assignments,
	}, nil
}
