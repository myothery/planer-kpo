package main

import (
	"context"
	"database/sql"
	"errors"
	"log"

	"kpo/store"
)

// App is the local API the Svelte UI calls. There is no account and no server.
type App struct {
	ctx    context.Context
	db     *sql.DB
	dbPath string
	err    error
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	path, err := store.DefaultPath()
	if err != nil {
		a.err = err
		log.Println(err)
		return
	}
	a.dbPath = path
	db, err := store.Open(path)
	if err != nil {
		a.err = err
		log.Printf("не удалось открыть базу (%s): %v", path, err)
		return
	}
	a.db = db
	log.Printf("база данных: %s", path)
}

func (a *App) shutdown(context.Context) {
	if a.db != nil {
		_ = a.db.Close()
	}
}

func (a *App) ready() error {
	if a.err != nil {
		return a.err
	}
	if a.db == nil {
		return errors.New("База данных не открыта")
	}
	return nil
}

func (a *App) Info() (store.AppInfo, error) {
	if err := a.ready(); err != nil {
		return store.AppInfo{}, err
	}
	return store.AppInfo{DBPath: a.dbPath, Today: store.DateString(store.TodayDate())}, nil
}

func (a *App) Holidays() []store.Holiday {
	return store.Holidays()
}

func (a *App) Today() (store.TodayData, error) {
	if err := a.ready(); err != nil {
		return store.TodayData{}, err
	}
	return store.LoadToday(a.db, store.TodayDate())
}

func (a *App) ListTasks(date string) ([]store.TaskItem, error) {
	if err := a.ready(); err != nil {
		return nil, err
	}
	day, err := store.ParseDate(date)
	if err != nil {
		return nil, err
	}
	return store.ListTasksOn(a.db, day)
}

func (a *App) SaveTask(in store.TaskInput) (store.TaskItem, error) {
	if err := a.ready(); err != nil {
		return store.TaskItem{}, err
	}
	return store.SaveTask(a.db, in)
}

func (a *App) DeleteTask(id string) error {
	if err := a.ready(); err != nil {
		return err
	}
	return store.DeleteTask(a.db, id)
}

func (a *App) SetTaskDone(id, date string, done bool) error {
	if err := a.ready(); err != nil {
		return err
	}
	return store.SetTaskDone(a.db, id, date, done)
}

func (a *App) TaskMarks(from, to string) ([]string, error) {
	if err := a.ready(); err != nil {
		return nil, err
	}
	return store.TaskMarks(a.db, from, to)
}

func (a *App) ListSubjects() ([]store.Subject, error) {
	if err := a.ready(); err != nil {
		return nil, err
	}
	return store.ListSubjects(a.db)
}

func (a *App) SaveSubject(in store.SubjectInput) (store.Subject, error) {
	if err := a.ready(); err != nil {
		return store.Subject{}, err
	}
	return store.SaveSubject(a.db, in)
}

func (a *App) DeleteSubject(id string) error {
	if err := a.ready(); err != nil {
		return err
	}
	return store.DeleteSubject(a.db, id)
}

func (a *App) ListAssignments(filter string) ([]store.Assignment, error) {
	if err := a.ready(); err != nil {
		return nil, err
	}
	return store.ListAssignments(a.db, store.TodayDate(), filter)
}

func (a *App) SaveAssignment(in store.AssignmentInput) (store.Assignment, error) {
	if err := a.ready(); err != nil {
		return store.Assignment{}, err
	}
	return store.SaveAssignment(a.db, in)
}

func (a *App) DeleteAssignment(id string) error {
	if err := a.ready(); err != nil {
		return err
	}
	return store.DeleteAssignment(a.db, id)
}

func (a *App) SetAssignmentStatus(id, status string) error {
	if err := a.ready(); err != nil {
		return err
	}
	return store.SetAssignmentStatus(a.db, id, status)
}

func (a *App) ListCategories() ([]store.Category, error) {
	if err := a.ready(); err != nil {
		return nil, err
	}
	return store.ListCategories(a.db)
}

func (a *App) SaveCategory(in store.CategoryInput) (store.Category, error) {
	if err := a.ready(); err != nil {
		return store.Category{}, err
	}
	return store.SaveCategory(a.db, in)
}

func (a *App) DeleteCategory(id string) error {
	if err := a.ready(); err != nil {
		return err
	}
	return store.DeleteCategory(a.db, id)
}

func (a *App) ListTransactions(month string) ([]store.Transaction, error) {
	if err := a.ready(); err != nil {
		return nil, err
	}
	return store.ListTransactions(a.db, month)
}

func (a *App) SaveTransaction(in store.TransactionInput) (store.Transaction, error) {
	if err := a.ready(); err != nil {
		return store.Transaction{}, err
	}
	return store.SaveTransaction(a.db, in)
}

func (a *App) DeleteTransaction(id string) error {
	if err := a.ready(); err != nil {
		return err
	}
	return store.DeleteTransaction(a.db, id)
}

func (a *App) SaveBudget(in store.BudgetInput) error {
	if err := a.ready(); err != nil {
		return err
	}
	return store.SaveBudget(a.db, in)
}

func (a *App) MonthSummary(month string) (store.MonthSummary, error) {
	if err := a.ready(); err != nil {
		return store.MonthSummary{}, err
	}
	return store.LoadSummary(a.db, month)
}
