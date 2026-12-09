package store

type AppInfo struct {
	DBPath string `json:"dbPath"`
	Today  string `json:"today"`
}

type Holiday struct {
	Date string `json:"date"`
	Name string `json:"name"`
}

type TaskInput struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	DueDate    string `json:"dueDate"`
	DueTime    string `json:"dueTime"`
	Priority   string `json:"priority"`
	Recurrence string `json:"recurrence"`
}

type TaskItem struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	DueDate    string `json:"dueDate"`
	DueTime    string `json:"dueTime"`
	Priority   string `json:"priority"`
	Recurrence string `json:"recurrence"`
	Done       bool   `json:"done"`
	OnDate     string `json:"onDate"`
}

type TodayData struct {
	Date        string       `json:"date"`
	Weekday     string       `json:"weekday"`
	Holiday     string       `json:"holiday"`
	Weekend     bool         `json:"weekend"`
	Tasks       []TaskItem   `json:"tasks"`
	Assignments []Assignment `json:"assignments"`
}

type Subject struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Teacher   string `json:"teacher"`
	Color     string `json:"color"`
	CreatedAt string `json:"createdAt"`
}

type SubjectInput struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Teacher string `json:"teacher"`
	Color   string `json:"color"`
}

type Assignment struct {
	ID           string `json:"id"`
	SubjectID    string `json:"subjectId"`
	SubjectName  string `json:"subjectName"`
	SubjectColor string `json:"subjectColor"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	DeadlineDate string `json:"deadlineDate"`
	DeadlineTime string `json:"deadlineTime"`
	Priority     string `json:"priority"`
	Status       string `json:"status"`
	Overdue      bool   `json:"overdue"`
}

type AssignmentInput struct {
	ID           string `json:"id"`
	SubjectID    string `json:"subjectId"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	DeadlineDate string `json:"deadlineDate"`
	DeadlineTime string `json:"deadlineTime"`
	Priority     string `json:"priority"`
	Status       string `json:"status"`
}

type Category struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Color string `json:"color"`
}

type CategoryInput struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type Transaction struct {
	ID           string  `json:"id"`
	CategoryID   string  `json:"categoryId"`
	CategoryName string  `json:"categoryName"`
	Kind         string  `json:"kind"`
	Color        string  `json:"color"`
	Amount       float64 `json:"amount"`
	OccurredOn   string  `json:"occurredOn"`
	Note         string  `json:"note"`
}

type TransactionInput struct {
	ID         string  `json:"id"`
	CategoryID string  `json:"categoryId"`
	Amount     float64 `json:"amount"`
	OccurredOn string  `json:"occurredOn"`
	Note       string  `json:"note"`
}

type BudgetInput struct {
	CategoryID string  `json:"categoryId"`
	Month      string  `json:"month"`
	Limit      float64 `json:"limit"`
}

type SummaryLine struct {
	CategoryID string  `json:"categoryId"`
	Name       string  `json:"name"`
	Kind       string  `json:"kind"`
	Color      string  `json:"color"`
	Amount     float64 `json:"amount"`
	Limit      float64 `json:"limit"`
	Bar        int     `json:"bar"`
	Warn       bool    `json:"warn"`
	Over       bool    `json:"over"`
}

type MonthSummary struct {
	Month   string        `json:"month"`
	Income  float64       `json:"income"`
	Expense float64       `json:"expense"`
	Balance float64       `json:"balance"`
	Lines   []SummaryLine `json:"lines"`
}
