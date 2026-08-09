package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

func TestMain(m *testing.M) {
	bcryptCost = bcrypt.MinCost
	h, _ := bcrypt.GenerateFromPassword([]byte("dand_dummy_test_salt"), bcryptCost)
	dummyHash = string(h)
	os.Exit(m.Run())
}

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory db: %v", err)
	}
	if err := migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestOpenDBUsesPrivatePermissions(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	vol := filepath.VolumeName(home)
	if vol != "" {
		t.Setenv("HOMEDRIVE", vol)
		t.Setenv("HOMEPATH", strings.TrimPrefix(home, vol))
	}

	db, err := openDB()
	if err != nil {
		t.Fatalf("openDB: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	dirInfo, err := os.Stat(filepath.Join(home, ".dand"))
	if err != nil {
		t.Fatalf("stat db dir: %v", err)
	}
	dbInfo, err := os.Stat(filepath.Join(home, ".dand", "dand.db"))
	if err != nil {
		t.Fatalf("stat db file: %v", err)
	}

	if runtime.GOOS != "windows" {
		if got := dirInfo.Mode().Perm(); got != 0o700 {
			t.Fatalf("db dir permissions = %o, want 700", got)
		}
		if got := dbInfo.Mode().Perm(); got != 0o600 {
			t.Fatalf("db file permissions = %o, want 600", got)
		}
	}
}

// ─── User tests ───────────────────────────────────────────────────────────────

func TestCreateAndGetUser(t *testing.T) {
	db := newTestDB(t)

	u, err := dbCreateUser(db, "홍길동", "hong@test.kr", "hash1", "student")
	if err != nil {
		t.Fatalf("dbCreateUser: %v", err)
	}
	if u.ID == 0 {
		t.Error("expected non-zero ID")
	}
	if u.Name != "홍길동" || u.Email != "hong@test.kr" {
		t.Errorf("unexpected user fields: %+v", u)
	}

	byEmail, err := dbGetUserByEmail(db, "hong@test.kr")
	if err != nil {
		t.Fatalf("dbGetUserByEmail: %v", err)
	}
	if byEmail.ID != u.ID {
		t.Errorf("id mismatch: got %d want %d", byEmail.ID, u.ID)
	}

	byID, err := dbGetUserByID(db, u.ID)
	if err != nil {
		t.Fatalf("dbGetUserByID: %v", err)
	}
	if byID.Email != u.Email {
		t.Errorf("email mismatch: got %s want %s", byID.Email, u.Email)
	}
}

func TestDuplicateEmailIsRejected(t *testing.T) {
	db := newTestDB(t)
	_, err := dbCreateUser(db, "A", "dup@test.kr", "h", "student")
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	_, err = dbCreateUser(db, "B", "dup@test.kr", "h", "student")
	if err == nil {
		t.Error("expected error for duplicate email, got nil")
	}
}

func TestUpdateSettings(t *testing.T) {
	db := newTestDB(t)
	u, _ := dbCreateUser(db, "이름", "s@t.kr", "h", "student")

	if err := dbUpdateSettings(db, u.ID, "사법시험", "2026-11-11"); err != nil {
		t.Fatalf("dbUpdateSettings: %v", err)
	}
	updated, _ := dbGetUserByID(db, u.ID)
	if updated.ExamName != "사법시험" || updated.ExamDate != "2026-11-11" {
		t.Errorf("settings not saved: %+v", updated)
	}
}

func TestUpdatePassword(t *testing.T) {
	db := newTestDB(t)
	u, _ := dbCreateUser(db, "이름", "p@t.kr", "oldhash", "student")

	newHash, _ := hashPassword("newpass")
	if err := dbUpdatePassword(db, u.ID, newHash); err != nil {
		t.Fatalf("dbUpdatePassword: %v", err)
	}
	updated, _ := dbGetUserByID(db, u.ID)
	if !checkPassword(updated.PasswordHash, "newpass") {
		t.Error("password not updated correctly")
	}
}

func TestListStudents(t *testing.T) {
	db := newTestDB(t)
	dbCreateUser(db, "관리자", "admin@t.kr", "h", "admin")
	dbCreateUser(db, "학생1", "s1@t.kr", "h", "student")
	dbCreateUser(db, "학생2", "s2@t.kr", "h", "student")

	students, err := dbListStudents(db)
	if err != nil {
		t.Fatalf("dbListStudents: %v", err)
	}
	if len(students) != 2 {
		t.Errorf("expected 2 students, got %d", len(students))
	}
	for _, s := range students {
		if s.Role != "student" {
			t.Errorf("admin should not appear in student list")
		}
	}
}

// ─── Task tests ───────────────────────────────────────────────────────────────

func makeUser(t *testing.T, db *sql.DB) *User {
	t.Helper()
	u, err := dbCreateUser(db, "테스터", "tester@t.kr", "h", "student")
	if err != nil {
		t.Fatalf("makeUser: %v", err)
	}
	return u
}

func TestAddAndGetTasks(t *testing.T) {
	db := newTestDB(t)
	u := makeUser(t, db)

	inp := TaskInput{
		WeekStart: "2026-05-11",
		DayIndex:  2,
		Subject:   "민법",
		Topic:     "의사표시의 하자",
		Goal:      "착오·사기·강박 정리",
		Keyword:   "동기의 착오",
		Minutes:   60,
	}
	task, err := dbAddTask(db, u.ID, inp)
	if err != nil {
		t.Fatalf("dbAddTask: %v", err)
	}
	if task.ID == "" {
		t.Error("task ID should be non-empty UUID")
	}
	if task.Subject != "민법" || task.DayIndex != 2 {
		t.Errorf("unexpected task fields: %+v", task)
	}
	if task.Done {
		t.Error("new task should not be done")
	}

	tasks, err := dbGetTasks(db, u.ID, "2026-05-11")
	if err != nil {
		t.Fatalf("dbGetTasks: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].ID != task.ID {
		t.Errorf("task ID mismatch")
	}
}

func TestGetTasksReturnsEmptySlice(t *testing.T) {
	db := newTestDB(t)
	u := makeUser(t, db)

	tasks, err := dbGetTasks(db, u.ID, "2026-05-11")
	if err != nil {
		t.Fatalf("dbGetTasks: %v", err)
	}
	if tasks == nil {
		t.Error("expected non-nil empty slice")
	}
	if len(tasks) != 0 {
		t.Errorf("expected 0 tasks, got %d", len(tasks))
	}
}

func TestToggleTask(t *testing.T) {
	db := newTestDB(t)
	u := makeUser(t, db)
	task, _ := dbAddTask(db, u.ID, TaskInput{WeekStart: "2026-05-11", DayIndex: 0, Subject: "헌법", Topic: "기본권", Minutes: 60})

	toggled, err := dbToggleTask(db, task.ID, u.ID)
	if err != nil {
		t.Fatalf("dbToggleTask: %v", err)
	}
	if !toggled.Done {
		t.Error("task should be done after first toggle")
	}

	toggled2, _ := dbToggleTask(db, task.ID, u.ID)
	if toggled2.Done {
		t.Error("task should be undone after second toggle")
	}
}

func TestUpdateTask(t *testing.T) {
	db := newTestDB(t)
	u := makeUser(t, db)
	task, _ := dbAddTask(db, u.ID, TaskInput{WeekStart: "2026-05-11", DayIndex: 0, Subject: "형법", Topic: "원본주제", Minutes: 60})

	task.Topic = "수정된주제"
	task.Minutes = 90
	if err := dbUpdateTask(db, *task); err != nil {
		t.Fatalf("dbUpdateTask: %v", err)
	}
	updated, _ := dbGetTaskByID(db, task.ID)
	if updated.Topic != "수정된주제" || updated.Minutes != 90 {
		t.Errorf("task not updated: %+v", updated)
	}
}

func TestDeleteTask(t *testing.T) {
	db := newTestDB(t)
	u := makeUser(t, db)
	task, _ := dbAddTask(db, u.ID, TaskInput{WeekStart: "2026-05-11", DayIndex: 0, Subject: "행정법", Topic: "삭제테스트", Minutes: 30})

	if err := dbDeleteTask(db, task.ID, u.ID); err != nil {
		t.Fatalf("dbDeleteTask: %v", err)
	}
	tasks, _ := dbGetTasks(db, u.ID, "2026-05-11")
	if len(tasks) != 0 {
		t.Errorf("task should have been deleted, got %d tasks", len(tasks))
	}
}

func TestTaskBelongsToUser(t *testing.T) {
	db := newTestDB(t)
	u1 := makeUser(t, db)
	u2, _ := dbCreateUser(db, "다른유저", "other@t.kr", "h", "student")

	task, _ := dbAddTask(db, u1.ID, TaskInput{WeekStart: "2026-05-11", DayIndex: 0, Subject: "민법", Topic: "소유권", Minutes: 45})

	if err := dbDeleteTask(db, task.ID, u2.ID); err == nil {
		t.Fatal("dbDeleteTask with wrong user should fail")
	}
	tasks, _ := dbGetTasks(db, u1.ID, "2026-05-11")
	if len(tasks) != 1 {
		t.Error("task deleted by wrong user — ownership not enforced")
	}

	if _, err := dbToggleTask(db, task.ID, u2.ID); err == nil {
		t.Fatal("dbToggleTask with wrong user should fail")
	}

	task.Topic = "탈취 수정"
	task.UserID = u2.ID
	if err := dbUpdateTask(db, *task); err == nil {
		t.Fatal("dbUpdateTask with wrong user should fail")
	}

	unchanged, err := dbGetTaskByID(db, task.ID)
	if err != nil {
		t.Fatalf("dbGetTaskByID: %v", err)
	}
	if unchanged.Topic == "탈취 수정" || unchanged.Done {
		t.Errorf("task changed by wrong user: %+v", unchanged)
	}
}

func TestTaskStats(t *testing.T) {
	db := newTestDB(t)
	u := makeUser(t, db)

	ws := "2026-05-11"
	t1, _ := dbAddTask(db, u.ID, TaskInput{WeekStart: ws, DayIndex: 0, Subject: "민법", Topic: "A", Minutes: 60})
	t2, _ := dbAddTask(db, u.ID, TaskInput{WeekStart: ws, DayIndex: 1, Subject: "형법", Topic: "B", Minutes: 60})
	dbAddTask(db, u.ID, TaskInput{WeekStart: ws, DayIndex: 2, Subject: "행정법", Topic: "C", Minutes: 60})

	dbToggleTask(db, t1.ID, u.ID)
	dbToggleTask(db, t2.ID, u.ID)

	done, total := dbTaskStats(db, u.ID, ws)
	if total != 3 {
		t.Errorf("expected total 3, got %d", total)
	}
	if done != 2 {
		t.Errorf("expected done 2, got %d", done)
	}
}
