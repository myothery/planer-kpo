package store

import (
	"database/sql"
	"errors"
	"time"
)

func ListSubjects(db *sql.DB) ([]Subject, error) {
	rows, err := db.Query(`
		SELECT id, name, teacher, color, created_at
		FROM subjects
		ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Subject{}
	for rows.Next() {
		var s Subject
		if err := rows.Scan(&s.ID, &s.Name, &s.Teacher, &s.Color, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func SaveSubject(db *sql.DB, in SubjectInput) (Subject, error) {
	name, err := normTitle(in.Name)
	if err != nil {
		return Subject{}, err
	}
	teacher, err := normText(in.Teacher, 120)
	if err != nil {
		return Subject{}, err
	}
	color, err := normColor(in.Color)
	if err != nil {
		return Subject{}, err
	}
	now := stamp(time.Now())
	id := in.ID
	if id == "" {
		id = newID()
		_, err = db.Exec(`
			INSERT INTO subjects (id, name, teacher, color, created_at)
			VALUES (?, ?, ?, ?, ?)
		`, id, name, teacher, color, now)
	} else {
		res, errUpdate := db.Exec(`
			UPDATE subjects SET name = ?, teacher = ?, color = ? WHERE id = ?
		`, name, teacher, color, id)
		if errUpdate != nil {
			return Subject{}, errUpdate
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return Subject{}, errors.New("Предмет не найден")
		}
	}
	if err != nil {
		return Subject{}, err
	}
	return subjectByID(db, id)
}

func subjectByID(db *sql.DB, id string) (Subject, error) {
	var s Subject
	err := db.QueryRow(`
		SELECT id, name, teacher, color, created_at FROM subjects WHERE id = ?
	`, id).Scan(&s.ID, &s.Name, &s.Teacher, &s.Color, &s.CreatedAt)
	if err == sql.ErrNoRows {
		return Subject{}, errors.New("Предмет не найден")
	}
	return s, err
}

func DeleteSubject(db *sql.DB, id string) error {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM assignments WHERE subject_id = ?`, id).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return errors.New("Сначала удалите задания по этому предмету")
	}
	res, err := db.Exec(`DELETE FROM subjects WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return errors.New("Предмет не найден")
	}
	return nil
}

// ListAssignments returns homework.
// filter "soon" keeps open items due within 7 days, including overdue ones.
// Any other filter returns everything.
func ListAssignments(db *sql.DB, today time.Time, filter string) ([]Assignment, error) {
	if filter == "soon" {
		return listAssignments(db, today, 7)
	}
	return listAssignments(db, today, -1)
}

func listAssignments(db *sql.DB, today time.Time, withinDays int) ([]Assignment, error) {
	today = dateOnly(today)
	query := `
		SELECT a.id, a.subject_id, s.name, s.color, a.title, a.description,
		       a.deadline_date, COALESCE(a.deadline_time, ''), a.priority, a.status
		FROM assignments a
		JOIN subjects s ON s.id = a.subject_id
	`
	args := []any{}
	if withinDays >= 0 {
		limit := DateString(today.AddDate(0, 0, withinDays))
		query += ` WHERE a.status != 'done' AND a.deadline_date <= ?`
		args = append(args, limit)
	}
	query += ` ORDER BY a.deadline_date, COALESCE(NULLIF(a.deadline_time, ''), '99:99'), a.title`
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Assignment{}
	todayStr := DateString(today)
	for rows.Next() {
		var a Assignment
		if err := rows.Scan(
			&a.ID, &a.SubjectID, &a.SubjectName, &a.SubjectColor, &a.Title, &a.Description,
			&a.DeadlineDate, &a.DeadlineTime, &a.Priority, &a.Status,
		); err != nil {
			return nil, err
		}
		a.Overdue = a.Status != "done" && a.DeadlineDate < todayStr
		out = append(out, a)
	}
	return out, rows.Err()
}

func SaveAssignment(db *sql.DB, in AssignmentInput) (Assignment, error) {
	title, err := normTitle(in.Title)
	if err != nil {
		return Assignment{}, err
	}
	description, err := normText(in.Description, 4000)
	if err != nil {
		return Assignment{}, err
	}
	if _, err := ParseDate(in.DeadlineDate); err != nil {
		return Assignment{}, err
	}
	tod, err := normTime(in.DeadlineTime)
	if err != nil {
		return Assignment{}, err
	}
	priority, err := normPriority(in.Priority)
	if err != nil {
		return Assignment{}, err
	}
	status, err := normStatus(in.Status)
	if err != nil {
		return Assignment{}, err
	}
	var subjectExists int
	if err := db.QueryRow(`SELECT COUNT(*) FROM subjects WHERE id = ?`, in.SubjectID).Scan(&subjectExists); err != nil {
		return Assignment{}, err
	}
	if subjectExists == 0 {
		return Assignment{}, errors.New("Выберите предмет")
	}
	now := stamp(time.Now())
	id := in.ID
	if id == "" {
		id = newID()
		_, err = db.Exec(`
			INSERT INTO assignments (
				id, subject_id, title, description, deadline_date, deadline_time,
				priority, status, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, id, in.SubjectID, title, description, in.DeadlineDate, nullTime(tod), priority, status, now, now)
	} else {
		res, errUpdate := db.Exec(`
			UPDATE assignments
			SET subject_id = ?, title = ?, description = ?, deadline_date = ?, deadline_time = ?,
			    priority = ?, status = ?, updated_at = ?
			WHERE id = ?
		`, in.SubjectID, title, description, in.DeadlineDate, nullTime(tod), priority, status, now, id)
		if errUpdate != nil {
			return Assignment{}, errUpdate
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return Assignment{}, errors.New("Задание не найдено")
		}
	}
	if err != nil {
		return Assignment{}, err
	}
	return assignmentByID(db, id, TodayDate())
}

func assignmentByID(db *sql.DB, id string, today time.Time) (Assignment, error) {
	var a Assignment
	err := db.QueryRow(`
		SELECT a.id, a.subject_id, s.name, s.color, a.title, a.description,
		       a.deadline_date, COALESCE(a.deadline_time, ''), a.priority, a.status
		FROM assignments a
		JOIN subjects s ON s.id = a.subject_id
		WHERE a.id = ?
	`, id).Scan(
		&a.ID, &a.SubjectID, &a.SubjectName, &a.SubjectColor, &a.Title, &a.Description,
		&a.DeadlineDate, &a.DeadlineTime, &a.Priority, &a.Status,
	)
	if err == sql.ErrNoRows {
		return Assignment{}, errors.New("Задание не найдено")
	}
	if err != nil {
		return Assignment{}, err
	}
	a.Overdue = a.Status != "done" && a.DeadlineDate < DateString(dateOnly(today))
	return a, nil
}

func DeleteAssignment(db *sql.DB, id string) error {
	res, err := db.Exec(`DELETE FROM assignments WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("Задание не найдено")
	}
	return nil
}

func SetAssignmentStatus(db *sql.DB, id, status string) error {
	status, err := normStatus(status)
	if err != nil {
		return err
	}
	res, err := db.Exec(`UPDATE assignments SET status = ?, updated_at = ? WHERE id = ?`, status, stamp(time.Now()), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("Задание не найдено")
	}
	return nil
}
