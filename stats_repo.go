package main

import "database/sql"

func dbTaskStats(db *sql.DB, userID int64, weekStart string) (done, total int) {
	row := db.QueryRow(`SELECT COUNT(*), SUM(done) FROM tasks WHERE user_id=? AND week_start=?`, userID, weekStart)
	var sumDone sql.NullInt64
	row.Scan(&total, &sumDone)
	return int(sumDone.Int64), total
}

func dbTaskStatsAll(db *sql.DB, userID int64) (done, total int) {
	row := db.QueryRow(`SELECT COUNT(*), SUM(done) FROM tasks WHERE user_id=?`, userID)
	var sumDone sql.NullInt64
	row.Scan(&total, &sumDone)
	return int(sumDone.Int64), total
}
