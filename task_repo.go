package main

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

func dbGetTasks(db *sql.DB, userID int64, weekStart string) ([]Task, error) {
	rows, err := db.Query(
		`SELECT id, user_id, week_start, day_index, subject, topic, goal, keyword, minutes, done, created_at
		 FROM tasks WHERE user_id = ? AND week_start = ? ORDER BY day_index, created_at`,
		userID, weekStart,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		t := Task{}
		var done int
		if err := rows.Scan(&t.ID, &t.UserID, &t.WeekStart, &t.DayIndex, &t.Subject, &t.Topic, &t.Goal, &t.Keyword, &t.Minutes, &done, &t.CreatedAt); err != nil {
			return nil, err
		}
		t.Done = done == 1
		tasks = append(tasks, t)
	}
	if tasks == nil {
		tasks = []Task{}
	}
	return tasks, rows.Err()
}

func dbAddTask(db *sql.DB, userID int64, inp TaskInput) (*Task, error) {
	id := uuid.New().String()
	now := time.Now().Format("2006-01-02T15:04:05")
	_, err := db.Exec(
		`INSERT INTO tasks (id, user_id, week_start, day_index, subject, topic, goal, keyword, minutes, done, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?)`,
		id, userID, inp.WeekStart, inp.DayIndex, inp.Subject, inp.Topic, inp.Goal, inp.Keyword, inp.Minutes, now,
	)
	if err != nil {
		return nil, err
	}
	return dbGetTaskByIDForUser(db, id, userID)
}

func dbUpdateTask(db *sql.DB, t Task) error {
	res, err := db.Exec(
		`UPDATE tasks SET week_start=?, day_index=?, subject=?, topic=?, goal=?, keyword=?, minutes=?, done=?
		 WHERE id=? AND user_id=?`,
		t.WeekStart, t.DayIndex, t.Subject, t.Topic, t.Goal, t.Keyword, t.Minutes, boolToInt(t.Done),
		t.ID, t.UserID,
	)
	if err != nil {
		return err
	}
	return requireAffected(res)
}

func dbToggleTask(db *sql.DB, id string, userID int64) (*Task, error) {
	res, err := db.Exec(
		`UPDATE tasks SET done = CASE WHEN done=1 THEN 0 ELSE 1 END WHERE id=? AND user_id=?`,
		id, userID,
	)
	if err != nil {
		return nil, err
	}
	if err := requireAffected(res); err != nil {
		return nil, err
	}
	return dbGetTaskByIDForUser(db, id, userID)
}

func dbDeleteTask(db *sql.DB, id string, userID int64) error {
	res, err := db.Exec(`DELETE FROM tasks WHERE id=? AND user_id=?`, id, userID)
	if err != nil {
		return err
	}
	return requireAffected(res)
}

func dbGetTaskByID(db *sql.DB, id string) (*Task, error) {
	row := db.QueryRow(
		`SELECT id, user_id, week_start, day_index, subject, topic, goal, keyword, minutes, done, created_at FROM tasks WHERE id=?`,
		id,
	)
	return scanTask(row)
}

func dbGetTaskByIDForUser(db *sql.DB, id string, userID int64) (*Task, error) {
	row := db.QueryRow(
		`SELECT id, user_id, week_start, day_index, subject, topic, goal, keyword, minutes, done, created_at
		 FROM tasks WHERE id=? AND user_id=?`,
		id, userID,
	)
	return scanTask(row)
}

func scanTask(row *sql.Row) (*Task, error) {
	t := &Task{}
	var done int
	if err := row.Scan(&t.ID, &t.UserID, &t.WeekStart, &t.DayIndex, &t.Subject, &t.Topic, &t.Goal, &t.Keyword, &t.Minutes, &done, &t.CreatedAt); err != nil {
		return nil, err
	}
	t.Done = done == 1
	return t, nil
}

func requireAffected(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
