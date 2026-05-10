package main

import "database/sql"

func dbCreateUser(db *sql.DB, name, email, hash, role string) (*User, error) {
	res, err := db.Exec(
		`INSERT INTO users (name, email, password_hash, role) VALUES (?, ?, ?, ?)`,
		name, email, hash, role,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return dbGetUserByID(db, id)
}

func dbGetUserByEmail(db *sql.DB, email string) (*User, error) {
	row := db.QueryRow(
		`SELECT id, name, email, password_hash, role, exam_name, exam_date, failed_login_count, locked_until, created_at FROM users WHERE email = ?`,
		email,
	)
	return scanUser(row)
}

func dbGetUserByID(db *sql.DB, id int64) (*User, error) {
	row := db.QueryRow(
		`SELECT id, name, email, password_hash, role, exam_name, exam_date, failed_login_count, locked_until, created_at FROM users WHERE id = ?`,
		id,
	)
	return scanUser(row)
}

func scanUser(row *sql.Row) (*User, error) {
	u := &User{}
	if err := row.Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.PasswordHash,
		&u.Role,
		&u.ExamName,
		&u.ExamDate,
		&u.FailedLoginCount,
		&u.LockedUntil,
		&u.CreatedAt,
	); err != nil {
		return nil, err
	}
	return u, nil
}

func dbUpdateSettings(db *sql.DB, userID int64, examName, examDate string) error {
	_, err := db.Exec(
		`UPDATE users SET exam_name = ?, exam_date = ? WHERE id = ?`,
		examName, examDate, userID,
	)
	return err
}

func dbUpdatePassword(db *sql.DB, userID int64, hash string) error {
	_, err := db.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, hash, userID)
	return err
}

func dbRecordLoginFailure(db *sql.DB, userID int64, lockedUntil string) error {
	_, err := db.Exec(
		`UPDATE users
		 SET failed_login_count = failed_login_count + 1,
		     locked_until = CASE WHEN ? = '' THEN locked_until ELSE ? END
		 WHERE id = ?`,
		lockedUntil, lockedUntil, userID,
	)
	return err
}

func dbResetLoginFailures(db *sql.DB, userID int64) error {
	_, err := db.Exec(
		`UPDATE users SET failed_login_count = 0, locked_until = '' WHERE id = ?`,
		userID,
	)
	return err
}

func dbListStudents(db *sql.DB) ([]User, error) {
	rows, err := db.Query(
		`SELECT id, name, email, password_hash, role, exam_name, exam_date, failed_login_count, locked_until, created_at FROM users WHERE role = 'student' ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		u := User{}
		if err := rows.Scan(
			&u.ID,
			&u.Name,
			&u.Email,
			&u.PasswordHash,
			&u.Role,
			&u.ExamName,
			&u.ExamDate,
			&u.FailedLoginCount,
			&u.LockedUntil,
			&u.CreatedAt,
		); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}
