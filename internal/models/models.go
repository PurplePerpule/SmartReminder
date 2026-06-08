package models

import (
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

type Reminder struct {
	ID          int
	Title       string
	Description string
	DueDate     time.Time
	Priority    string         // low, normal, high
	Status      string         // pending, done, postponed
	RepeatRule  sql.NullString // daily, weekly, monthly, yearly, or custom cron
	NotifiedAt  sql.NullTime
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// InitDB создаёт/открывает базу и выполняет миграции
func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	// Миграция
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS reminders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			description TEXT DEFAULT '',
			due_date DATETIME NOT NULL,
			priority TEXT DEFAULT 'normal',
			status TEXT DEFAULT 'pending',
			repeat_rule TEXT,
			notified_at DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_due_date ON reminders(due_date)`,
		`CREATE INDEX IF NOT EXISTS idx_status ON reminders(status)`,
	}

	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			return nil, err
		}
	}
	return db, nil
}

// CRUD методы

func CreateReminder(db *sql.DB, r *Reminder) (int64, error) {
	res, err := db.Exec(
		`INSERT INTO reminders (title, description, due_date, priority, repeat_rule, updated_at)
		 VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		r.Title, r.Description, r.DueDate, r.Priority, r.RepeatRule,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func GetReminder(db *sql.DB, id int) (*Reminder, error) {
	r := &Reminder{}
	err := db.QueryRow(
		`SELECT id, title, description, due_date, priority, status, repeat_rule, notified_at, created_at, updated_at
		 FROM reminders WHERE id=?`, id,
	).Scan(&r.ID, &r.Title, &r.Description, &r.DueDate, &r.Priority, &r.Status, &r.RepeatRule, &r.NotifiedAt, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func UpdateReminder(db *sql.DB, r *Reminder) error {
	_, err := db.Exec(
		`UPDATE reminders SET title=?, description=?, due_date=?, priority=?, repeat_rule=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		r.Title, r.Description, r.DueDate, r.Priority, r.RepeatRule, r.ID,
	)
	return err
}

func DeleteReminder(db *sql.DB, id int) error {
	_, err := db.Exec(`DELETE FROM reminders WHERE id=?`, id)
	return err
}

func ListReminders(db *sql.DB, filterStatus string) ([]Reminder, error) {
	query := `SELECT id, title, description, due_date, priority, status, repeat_rule, notified_at, created_at, updated_at
			  FROM reminders`
	args := []interface{}{}
	if filterStatus != "" && filterStatus != "all" {
		query += ` WHERE status = ?`
		args = append(args, filterStatus)
	}
	query += ` ORDER BY due_date ASC`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Reminder
	for rows.Next() {
		var r Reminder
		err := rows.Scan(&r.ID, &r.Title, &r.Description, &r.DueDate, &r.Priority, &r.Status, &r.RepeatRule, &r.NotifiedAt, &r.CreatedAt, &r.UpdatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, nil
}

func MarkReminderDone(db *sql.DB, id int) error {
	_, err := db.Exec(`UPDATE reminders SET status='done', updated_at=CURRENT_TIMESTAMP WHERE id=?`, id)
	return err
}

// GetDueReminders возвращает непросроченные напоминания со статусом pending и due_date <= now
func GetDueReminders(db *sql.DB, now time.Time) ([]Reminder, error) {
	rows, err := db.Query(
		`SELECT id, title, description, due_date, priority, status, repeat_rule, notified_at, created_at, updated_at
		 FROM reminders WHERE status='pending' AND due_date <= ?`,
		now,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Reminder
	for rows.Next() {
		var r Reminder
		if err := rows.Scan(&r.ID, &r.Title, &r.Description, &r.DueDate, &r.Priority, &r.Status, &r.RepeatRule, &r.NotifiedAt, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, nil
}
