package main

import (
	"context"
	"strings"
	"testing"
)

func newTestApp(t *testing.T) *App {
	t.Helper()
	db := newTestDB(t)
	a := &App{ctx: context.Background(), db: db}
	if err := seedAdmin(db); err != nil {
		t.Fatalf("seedAdmin: %v", err)
	}
	return a
}

// ─── Auth ─────────────────────────────────────────────────────────────────────

func TestRegister(t *testing.T) {
	a := newTestApp(t)

	dto, err := a.Register("김테스터", "tester@t.kr", "pass1234567")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if dto.Name != "김테스터" || dto.Email != "tester@t.kr" {
		t.Errorf("unexpected dto: %+v", dto)
	}
	if dto.Role != "student" {
		t.Errorf("expected student role, got %s", dto.Role)
	}
	if a.session == nil || a.session.Email != "tester@t.kr" {
		t.Error("session not set after Register")
	}
}

func TestRegisterValidation(t *testing.T) {
	a := newTestApp(t)

	cases := []struct {
		name, email, pass string
	}{
		{"", "e@t.kr", "pass1234567"},
		{"이름", "", "pass1234567"},
		{"이름", "e@t.kr", ""},
		{"이름", "e@t.kr", "short"},
	}
	for _, c := range cases {
		_, err := a.Register(c.name, c.email, c.pass)
		if err == nil {
			t.Errorf("Register(%q,%q,%q) should return error", c.name, c.email, c.pass)
		}
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	a := newTestApp(t)
	a.Register("A", "dup@t.kr", "pass1234567")
	_, err := a.Register("B", "dup@t.kr", "pass4567890")
	if err == nil {
		t.Error("expected error for duplicate email")
	}
}

func TestLogin(t *testing.T) {
	a := newTestApp(t)
	a.Register("유저", "u@t.kr", "pass1234567")
	a.Logout()

	dto, err := a.Login("u@t.kr", "pass1234567")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if dto.Email != "u@t.kr" {
		t.Errorf("unexpected email: %s", dto.Email)
	}
	if a.session == nil {
		t.Error("session should be set after login")
	}
}

func TestLoginWrongPassword(t *testing.T) {
	a := newTestApp(t)
	a.Register("유저", "u@t.kr", "pass1234567")
	a.Logout()

	_, err := a.Login("u@t.kr", "wrong")
	if err == nil {
		t.Error("expected error for wrong password")
	}
}

func TestLoginLocksAfterRepeatedFailures(t *testing.T) {
	a := newTestApp(t)
	a.Register("유저", "locked@t.kr", "pass1234567")
	a.Logout()

	for i := 0; i < maxLoginFailures; i++ {
		_, err := a.Login("locked@t.kr", "wrong")
		if err == nil {
			t.Fatalf("Login wrong password attempt %d should fail", i+1)
		}
	}

	_, err := a.Login("locked@t.kr", "pass1234567")
	if err == nil || !strings.Contains(err.Error(), "잠시 후") {
		t.Fatalf("expected lockout error, got %v", err)
	}
}

func TestLoginUnknownEmail(t *testing.T) {
	a := newTestApp(t)
	_, err := a.Login("nobody@t.kr", "pass")
	if err == nil {
		t.Error("expected error for unknown email")
	}
}

func TestLogout(t *testing.T) {
	a := newTestApp(t)
	a.Register("유저", "u@t.kr", "pass1234567")
	a.Logout()
	if a.session != nil {
		t.Error("session should be nil after logout")
	}
}

func TestGetCurrentUser(t *testing.T) {
	a := newTestApp(t)
	if a.GetCurrentUser() != nil {
		t.Error("GetCurrentUser should return nil when not logged in")
	}
	a.Register("유저", "u@t.kr", "pass1234567")
	if a.GetCurrentUser() == nil {
		t.Error("GetCurrentUser should return user when logged in")
	}
}

func TestAdminSeed(t *testing.T) {
	a := newTestApp(t)
	dto, err := a.Login("admin@dand.kr", "admin1234")
	if err != nil {
		t.Fatalf("admin login failed: %v", err)
	}
	if dto.Role != "admin" {
		t.Errorf("expected admin role, got %s", dto.Role)
	}
}

// ─── Tasks ────────────────────────────────────────────────────────────────────

func loginAsStudent(t *testing.T, a *App) {
	t.Helper()
	a.Register("학생", "student@t.kr", "pass1234567")
}

func TestGetTasksRequiresLogin(t *testing.T) {
	a := newTestApp(t)
	_, err := a.GetTasks("2026-05-11")
	if err == nil {
		t.Error("GetTasks should require login")
	}
}

func TestAddAndGetTasks_App(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	inp := TaskInput{WeekStart: "2026-05-11", DayIndex: 2, Subject: "민법", Topic: "의사표시", Minutes: 60}
	task, err := a.AddTask(inp)
	if err != nil {
		t.Fatalf("AddTask: %v", err)
	}
	if task.ID == "" || task.Done {
		t.Errorf("unexpected task: %+v", task)
	}

	tasks, err := a.GetTasks("2026-05-11")
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != task.ID {
		t.Errorf("expected 1 task with correct ID")
	}
}

func TestAddTaskValidation(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	_, err := a.AddTask(TaskInput{WeekStart: "2026-05-11", DayIndex: 0, Subject: "", Topic: "", Minutes: 60})
	if err == nil {
		t.Error("AddTask with empty subject/topic should return error")
	}

	_, err = a.AddTask(TaskInput{WeekStart: "bad-date", DayIndex: 0, Subject: "민법", Topic: "테스트", Minutes: 60})
	if err == nil {
		t.Error("AddTask with invalid weekStart should return error")
	}

	_, err = a.AddTask(TaskInput{WeekStart: "2026-05-11", DayIndex: 7, Subject: "민법", Topic: "테스트", Minutes: 60})
	if err == nil {
		t.Error("AddTask with invalid day should return error")
	}

	_, err = a.AddTask(TaskInput{WeekStart: "2026-05-11", DayIndex: 0, Subject: "민법", Topic: "테스트", Minutes: 721})
	if err == nil {
		t.Error("AddTask with excessive minutes should return error")
	}
}

func TestToggleTask_App(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	task, _ := a.AddTask(TaskInput{WeekStart: "2026-05-11", DayIndex: 0, Subject: "형법", Topic: "인과관계", Minutes: 60})

	toggled, err := a.ToggleTask(task.ID)
	if err != nil {
		t.Fatalf("ToggleTask: %v", err)
	}
	if !toggled.Done {
		t.Error("task should be done after toggle")
	}

	toggled2, _ := a.ToggleTask(task.ID)
	if toggled2.Done {
		t.Error("task should be undone after second toggle")
	}
}

func TestDeleteTask_App(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	task, _ := a.AddTask(TaskInput{WeekStart: "2026-05-11", DayIndex: 0, Subject: "헌법", Topic: "기본권", Minutes: 45})
	if err := a.DeleteTask(task.ID); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
	tasks, _ := a.GetTasks("2026-05-11")
	if len(tasks) != 0 {
		t.Errorf("task should be deleted, got %d", len(tasks))
	}
}

func TestUpdateTask_App(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	task, _ := a.AddTask(TaskInput{WeekStart: "2026-05-11", DayIndex: 0, Subject: "상법", Topic: "원본", Minutes: 60})
	task.Topic = "수정됨"
	task.Minutes = 90

	if err := a.UpdateTask(*task); err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	tasks, _ := a.GetTasks("2026-05-11")
	if tasks[0].Topic != "수정됨" || tasks[0].Minutes != 90 {
		t.Errorf("task not updated: %+v", tasks[0])
	}
}

func TestAddTaskDefaultsMinutes(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	task, err := a.AddTask(TaskInput{WeekStart: "2026-05-11", DayIndex: 0, Subject: "민법", Topic: "테스트", Minutes: 0})
	if err != nil {
		t.Fatalf("AddTask: %v", err)
	}
	if task.Minutes != 60 {
		t.Errorf("expected default 60 minutes, got %d", task.Minutes)
	}
}

// ─── Settings ─────────────────────────────────────────────────────────────────

func TestGetSettings(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	s, err := a.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if s == nil {
		t.Fatal("GetSettings returned nil")
	}
}

func TestSaveSettings(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	if err := a.SaveSettings("변호사시험", "2026-11-11"); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	s, _ := a.GetSettings()
	if s.ExamName != "변호사시험" || s.ExamDate != "2026-11-11" {
		t.Errorf("settings not saved: %+v", s)
	}
	// session should also be updated
	if a.session.ExamName != "변호사시험" {
		t.Error("session exam_name not synced")
	}
}

func TestSaveSettingsValidation(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	if err := a.SaveSettings("시험", "not-a-date"); err == nil {
		t.Error("SaveSettings with invalid date should return error")
	}
}

func TestChangePassword(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	if err := a.ChangePassword("pass1234567", "newpass4567890"); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	a.Logout()
	_, err := a.Login("student@t.kr", "newpass4567890")
	if err != nil {
		t.Errorf("login with new password failed: %v", err)
	}
}

func TestChangePasswordWrongCurrent(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	err := a.ChangePassword("wrongpass", "newpass4567890")
	if err == nil {
		t.Error("expected error for wrong current password")
	}
}

func TestChangePasswordValidation(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	err := a.ChangePassword("pass1234567", "short")
	if err == nil {
		t.Error("expected error for weak new password")
	}
}

// ─── Admin ────────────────────────────────────────────────────────────────────

func TestAdminGetAllStudents(t *testing.T) {
	a := newTestApp(t)

	// create a few students
	a.Register("학생1", "s1@t.kr", "pass1234567")
	a.Logout()
	a.Register("학생2", "s2@t.kr", "pass1234567")
	a.Logout()

	// login as admin
	a.Login("admin@dand.kr", "admin1234")

	summaries, err := a.AdminGetAllStudents("2026-05-11")
	if err != nil {
		t.Fatalf("AdminGetAllStudents: %v", err)
	}
	if len(summaries) != 2 {
		t.Errorf("expected 2 students, got %d", len(summaries))
	}
}

func TestAdminGetAllStudents_RequiresAdmin(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	_, err := a.AdminGetAllStudents("2026-05-11")
	if err == nil {
		t.Error("AdminGetAllStudents should require admin role")
	}
}

func TestAdminGetStudentTasks(t *testing.T) {
	a := newTestApp(t)

	// student adds some tasks
	a.Register("학생", "s@t.kr", "pass1234567")
	a.AddTask(TaskInput{WeekStart: "2026-05-11", DayIndex: 0, Subject: "민법", Topic: "테스트", Minutes: 60})
	studentID := a.session.ID
	a.Logout()

	a.Login("admin@dand.kr", "admin1234")
	tasks, err := a.AdminGetStudentTasks(studentID, "2026-05-11")
	if err != nil {
		t.Fatalf("AdminGetStudentTasks: %v", err)
	}
	if len(tasks) != 1 {
		t.Errorf("expected 1 task, got %d", len(tasks))
	}
}

func TestAdminGetStudentTasks_RequiresAdmin(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	_, err := a.AdminGetStudentTasks(1, "2026-05-11")
	if err == nil {
		t.Error("AdminGetStudentTasks should require admin role")
	}
}

func TestWeeklyRateCalculation(t *testing.T) {
	a := newTestApp(t)
	a.Register("학생", "s@t.kr", "pass1234567")
	studentID := a.session.ID

	ws := "2026-05-11"
	t1, _ := a.AddTask(TaskInput{WeekStart: ws, DayIndex: 0, Subject: "민법", Topic: "A", Minutes: 60})
	t2, _ := a.AddTask(TaskInput{WeekStart: ws, DayIndex: 1, Subject: "형법", Topic: "B", Minutes: 60})
	a.AddTask(TaskInput{WeekStart: ws, DayIndex: 2, Subject: "헌법", Topic: "C", Minutes: 60})

	a.ToggleTask(t1.ID)
	a.ToggleTask(t2.ID)
	a.Logout()

	a.Login("admin@dand.kr", "admin1234")
	summaries, _ := a.AdminGetAllStudents(ws)

	var found bool
	for _, s := range summaries {
		if s.ID == studentID {
			found = true
			expected := 66.0 // 2/3 * 100 rounded
			if s.WeeklyRate < 65 || s.WeeklyRate > 67 {
				t.Errorf("expected weekly rate ~66%%, got %.1f", s.WeeklyRate)
			}
			_ = expected
		}
	}
	if !found {
		t.Error("student not found in summaries")
	}
}

func TestValidateWeekStartMonday(t *testing.T) {
	a := newTestApp(t)
	loginAsStudent(t, a)

	// 2026-05-11 is Monday (valid)
	_, err := a.GetTasks("2026-05-11")
	if err != nil {
		t.Errorf("expected 2026-05-11 (Monday) to be valid, got: %v", err)
	}

	// 2026-05-12 is Tuesday (invalid)
	_, err = a.GetTasks("2026-05-12")
	if err == nil {
		t.Error("expected non-Monday weekStart to be rejected")
	}
}

func TestStudentSummariesSingleQueryMultipleWeeks(t *testing.T) {
	a := newTestApp(t)
	a.Register("학생A", "sa@t.kr", "pass1234567")
	idA := a.session.ID

	ws1 := "2026-05-11"
	ws2 := "2026-05-18"

	// Week 1: 2 tasks (1 done)
	t1, _ := a.AddTask(TaskInput{WeekStart: ws1, DayIndex: 0, Subject: "민법", Topic: "A", Minutes: 60})
	a.AddTask(TaskInput{WeekStart: ws1, DayIndex: 1, Subject: "형법", Topic: "B", Minutes: 60})
	a.ToggleTask(t1.ID)

	// Week 2: 1 task (1 done)
	t3, _ := a.AddTask(TaskInput{WeekStart: ws2, DayIndex: 0, Subject: "헌법", Topic: "C", Minutes: 60})
	a.ToggleTask(t3.ID)

	a.Logout()

	// Login as admin and query week 1
	a.Login("admin@dand.kr", "admin1234")
	summaries, err := a.AdminGetAllStudents(ws1)
	if err != nil {
		t.Fatalf("AdminGetAllStudents: %v", err)
	}

	var target *StudentSummary
	for i := range summaries {
		if summaries[i].ID == idA {
			target = &summaries[i]
			break
		}
	}
	if target == nil {
		t.Fatal("student not found")
	}

	// For ws1: weeklyRate = 1/2 = 50%
	if target.WeeklyRate != 50.0 {
		t.Errorf("expected weekly rate 50%%, got %.1f", target.WeeklyRate)
	}
	// Total rate = 2/3 = 66.67%
	if target.TotalRate < 66.0 || target.TotalRate > 67.0 {
		t.Errorf("expected total rate ~66.7%%, got %.1f", target.TotalRate)
	}
}
