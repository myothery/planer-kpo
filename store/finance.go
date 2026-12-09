package store

import (
	"database/sql"
	"errors"
	"sort"
	"time"
)

var categoryColors = []string{
	"#3d6b8a", "#6b5b8a", "#1f6f6a", "#a85a5a",
	"#c47b4a", "#8a7340", "#5a7a62", "#3d5a80",
}

func ListCategories(db *sql.DB) ([]Category, error) {
	rows, err := db.Query(`
		SELECT id, name, kind, color
		FROM categories
		ORDER BY CASE kind WHEN 'expense' THEN 0 ELSE 1 END, name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Category{}
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Kind, &c.Color); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func SaveCategory(db *sql.DB, in CategoryInput) (Category, error) {
	name, err := normTitle(in.Name)
	if err != nil {
		return Category{}, err
	}
	kind, err := normKind(in.Kind)
	if err != nil {
		return Category{}, err
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM categories`).Scan(&n); err != nil {
		return Category{}, err
	}
	color := categoryColors[n%len(categoryColors)]
	id := newID()
	_, err = db.Exec(`
		INSERT INTO categories (id, name, kind, color, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, id, name, kind, color, stamp(time.Now()))
	if err != nil {
		return Category{}, err
	}
	return categoryByID(db, id)
}

func categoryByID(db *sql.DB, id string) (Category, error) {
	var c Category
	err := db.QueryRow(`SELECT id, name, kind, color FROM categories WHERE id = ?`, id).
		Scan(&c.ID, &c.Name, &c.Kind, &c.Color)
	if err == sql.ErrNoRows {
		return Category{}, errors.New("Категория не найдена")
	}
	return c, err
}

func DeleteCategory(db *sql.DB, id string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM transactions WHERE category_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM budgets WHERE category_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM categories WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return errors.New("Категория не найдена")
	}
	return tx.Commit()
}

func ListTransactions(db *sql.DB, month string) ([]Transaction, error) {
	if _, err := ParseMonth(month); err != nil {
		return nil, err
	}
	rows, err := db.Query(`
		SELECT t.id, t.category_id, c.name, c.kind, c.color, t.amount_kop, t.occurred_on, t.note
		FROM transactions t
		JOIN categories c ON c.id = t.category_id
		WHERE substr(t.occurred_on, 1, 7) = ?
		ORDER BY t.occurred_on DESC, t.created_at DESC
	`, month)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Transaction{}
	for rows.Next() {
		var item Transaction
		var kop int64
		if err := rows.Scan(&item.ID, &item.CategoryID, &item.CategoryName, &item.Kind, &item.Color, &kop, &item.OccurredOn, &item.Note); err != nil {
			return nil, err
		}
		item.Amount = rubles(kop)
		out = append(out, item)
	}
	return out, rows.Err()
}

func SaveTransaction(db *sql.DB, in TransactionInput) (Transaction, error) {
	kop, err := ParseRubles(in.Amount)
	if err != nil {
		return Transaction{}, err
	}
	if _, err := ParseDate(in.OccurredOn); err != nil {
		return Transaction{}, err
	}
	note, err := normText(in.Note, 500)
	if err != nil {
		return Transaction{}, err
	}
	var exists int
	if err := db.QueryRow(`SELECT COUNT(*) FROM categories WHERE id = ?`, in.CategoryID).Scan(&exists); err != nil {
		return Transaction{}, err
	}
	if exists == 0 {
		return Transaction{}, errors.New("Выберите категорию")
	}
	id := in.ID
	if id == "" {
		id = newID()
		_, err = db.Exec(`
			INSERT INTO transactions (id, category_id, amount_kop, occurred_on, note, created_at)
			VALUES (?, ?, ?, ?, ?, ?)
		`, id, in.CategoryID, kop, in.OccurredOn, note, stamp(time.Now()))
	} else {
		res, errUpdate := db.Exec(`
			UPDATE transactions
			SET category_id = ?, amount_kop = ?, occurred_on = ?, note = ?
			WHERE id = ?
		`, in.CategoryID, kop, in.OccurredOn, note, id)
		if errUpdate != nil {
			return Transaction{}, errUpdate
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return Transaction{}, errors.New("Операция не найдена")
		}
	}
	if err != nil {
		return Transaction{}, err
	}
	return transactionByID(db, id)
}

func transactionByID(db *sql.DB, id string) (Transaction, error) {
	var item Transaction
	var kop int64
	err := db.QueryRow(`
		SELECT t.id, t.category_id, c.name, c.kind, c.color, t.amount_kop, t.occurred_on, t.note
		FROM transactions t
		JOIN categories c ON c.id = t.category_id
		WHERE t.id = ?
	`, id).Scan(&item.ID, &item.CategoryID, &item.CategoryName, &item.Kind, &item.Color, &kop, &item.OccurredOn, &item.Note)
	if err == sql.ErrNoRows {
		return Transaction{}, errors.New("Операция не найдена")
	}
	if err != nil {
		return Transaction{}, err
	}
	item.Amount = rubles(kop)
	return item, nil
}

func DeleteTransaction(db *sql.DB, id string) error {
	res, err := db.Exec(`DELETE FROM transactions WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("Операция не найдена")
	}
	return nil
}

func SaveBudget(db *sql.DB, in BudgetInput) error {
	if _, err := ParseMonth(in.Month); err != nil {
		return err
	}
	var kind string
	err := db.QueryRow(`SELECT kind FROM categories WHERE id = ?`, in.CategoryID).Scan(&kind)
	if err == sql.ErrNoRows {
		return errors.New("Категория не найдена")
	}
	if err != nil {
		return err
	}
	if kind != "expense" {
		return errors.New("Лимит задаётся только для расходов")
	}
	if in.Limit <= 0 {
		_, err := db.Exec(`DELETE FROM budgets WHERE category_id = ? AND month = ?`, in.CategoryID, in.Month)
		return err
	}
	kop, err := ParseRubles(in.Limit)
	if err != nil {
		return err
	}
	_, err = db.Exec(`
		INSERT INTO budgets (category_id, month, limit_kop) VALUES (?, ?, ?)
		ON CONFLICT (category_id, month) DO UPDATE SET limit_kop = excluded.limit_kop
	`, in.CategoryID, in.Month, kop)
	return err
}

func LoadSummary(db *sql.DB, month string) (MonthSummary, error) {
	if _, err := ParseMonth(month); err != nil {
		return MonthSummary{}, err
	}
	rows, err := db.Query(`
		SELECT c.id, c.name, c.kind, c.color, COALESCE(SUM(t.amount_kop), 0)
		FROM categories c
		LEFT JOIN transactions t
		  ON t.category_id = c.id AND substr(t.occurred_on, 1, 7) = ?
		GROUP BY c.id
	`, month)
	if err != nil {
		return MonthSummary{}, err
	}
	defer rows.Close()

	type row struct {
		line SummaryLine
		kop  int64
	}
	var items []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.line.CategoryID, &r.line.Name, &r.line.Kind, &r.line.Color, &r.kop); err != nil {
			return MonthSummary{}, err
		}
		items = append(items, r)
	}
	if err := rows.Err(); err != nil {
		return MonthSummary{}, err
	}

	limits := map[string]int64{}
	lrows, err := db.Query(`SELECT category_id, limit_kop FROM budgets WHERE month = ?`, month)
	if err != nil {
		return MonthSummary{}, err
	}
	defer lrows.Close()
	for lrows.Next() {
		var id string
		var kop int64
		if err := lrows.Scan(&id, &kop); err != nil {
			return MonthSummary{}, err
		}
		limits[id] = kop
	}
	if err := lrows.Err(); err != nil {
		return MonthSummary{}, err
	}

	var incomeKop, expenseKop, maxExpense int64
	for _, r := range items {
		if r.line.Kind == "expense" && r.kop > maxExpense {
			maxExpense = r.kop
		}
	}

	out := MonthSummary{Month: month, Lines: []SummaryLine{}}
	for _, r := range items {
		limit := limits[r.line.CategoryID]
		if r.kop == 0 && limit == 0 {
			continue
		}
		if r.line.Kind == "income" {
			incomeKop += r.kop
		} else {
			expenseKop += r.kop
		}
		r.line.Amount = rubles(r.kop)
		r.line.Limit = rubles(limit)
		if r.line.Kind == "expense" {
			r.line.Warn, r.line.Over = warns(r.kop, limit)
			r.line.Bar = barPercent(r.kop, limit, maxExpense)
		}
		out.Lines = append(out.Lines, r.line)
	}
	sort.Slice(out.Lines, func(i, j int) bool {
		if out.Lines[i].Kind != out.Lines[j].Kind {
			return out.Lines[i].Kind == "expense"
		}
		if out.Lines[i].Amount != out.Lines[j].Amount {
			return out.Lines[i].Amount > out.Lines[j].Amount
		}
		return out.Lines[i].Name < out.Lines[j].Name
	})
	out.Income = rubles(incomeKop)
	out.Expense = rubles(expenseKop)
	out.Balance = rubles(incomeKop - expenseKop)
	return out, nil
}

func barPercent(amount, limit, maxExpense int64) int {
	if amount <= 0 {
		return 0
	}
	denom := limit
	if denom <= 0 {
		denom = maxExpense
	}
	if denom <= 0 {
		return 0
	}
	p := int(amount * 100 / denom)
	if p > 100 {
		p = 100
	}
	if p == 0 {
		p = 1
	}
	return p
}
