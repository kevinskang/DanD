package main

import (
	"context"
	"database/sql"
	"errors"
)

type App struct {
	ctx     context.Context
	db      *sql.DB
	session *UserDTO
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	db, err := openDB()
	if err != nil {
		panic("failed to open database: " + err.Error())
	}
	a.db = db
	if err := seedAdmin(db); err != nil {
		panic("failed to seed admin: " + err.Error())
	}
}

// ─── Auth ─────────────────────────────────────────────────────────────────────

func (a *App) Register(name, email, password string) (*UserDTO, error) {
	if name == "" || email == "" || password == "" {
		return nil, errors.New("모든 필드를 입력해주세요")
	}
	if len(password) < 6 {
		return nil, errors.New("비밀번호는 6자 이상이어야 합니다")
	}
	hash, err := hashPassword(password)
	if err != nil {
		return nil, err
	}
	u, err := dbCreateUser(a.db, name, email, hash, "student")
	if err != nil {
		return nil, errors.New("이미 사용 중인 이메일입니다")
	}
	dto := toDTO(u)
	a.session = dto
	return dto, nil
}

func (a *App) Login(email, password string) (*UserDTO, error) {
	u, err := dbGetUserByEmail(a.db, email)
	if err != nil {
		return nil, errors.New("이메일 또는 비밀번호가 올바르지 않습니다")
	}
	if !checkPassword(u.PasswordHash, password) {
		return nil, errors.New("이메일 또는 비밀번호가 올바르지 않습니다")
	}
	dto := toDTO(u)
	a.session = dto
	return dto, nil
}

func (a *App) Logout() {
	a.session = nil
}

func (a *App) GetCurrentUser() *UserDTO {
	return a.session
}

// ─── Tasks ────────────────────────────────────────────────────────────────────

func (a *App) GetTasks(weekStart string) ([]Task, error) {
	if err := a.requireLogin(); err != nil {
		return nil, err
	}
	return dbGetTasks(a.db, a.session.ID, weekStart)
}

func (a *App) AddTask(input TaskInput) (*Task, error) {
	if err := a.requireLogin(); err != nil {
		return nil, err
	}
	if input.Subject == "" || input.Topic == "" {
		return nil, errors.New("과목과 학습 내용을 입력해주세요")
	}
	if input.Minutes <= 0 {
		input.Minutes = 60
	}
	return dbAddTask(a.db, a.session.ID, input)
}

func (a *App) UpdateTask(task Task) error {
	if err := a.requireLogin(); err != nil {
		return err
	}
	task.UserID = a.session.ID
	return dbUpdateTask(a.db, task)
}

func (a *App) DeleteTask(id string) error {
	if err := a.requireLogin(); err != nil {
		return err
	}
	return dbDeleteTask(a.db, id, a.session.ID)
}

func (a *App) ToggleTask(id string) (*Task, error) {
	if err := a.requireLogin(); err != nil {
		return nil, err
	}
	return dbToggleTask(a.db, id, a.session.ID)
}

// ─── Settings ─────────────────────────────────────────────────────────────────

func (a *App) GetSettings() (*UserSettings, error) {
	if err := a.requireLogin(); err != nil {
		return nil, err
	}
	return &UserSettings{
		ExamName: a.session.ExamName,
		ExamDate: a.session.ExamDate,
	}, nil
}

func (a *App) SaveSettings(examName, examDate string) error {
	if err := a.requireLogin(); err != nil {
		return err
	}
	if err := dbUpdateSettings(a.db, a.session.ID, examName, examDate); err != nil {
		return err
	}
	a.session.ExamName = examName
	a.session.ExamDate = examDate
	return nil
}

func (a *App) ChangePassword(currentPassword, newPassword string) error {
	if err := a.requireLogin(); err != nil {
		return err
	}
	u, err := dbGetUserByID(a.db, a.session.ID)
	if err != nil {
		return err
	}
	if !checkPassword(u.PasswordHash, currentPassword) {
		return errors.New("현재 비밀번호가 올바르지 않습니다")
	}
	if len(newPassword) < 6 {
		return errors.New("새 비밀번호는 6자 이상이어야 합니다")
	}
	hash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	return dbUpdatePassword(a.db, a.session.ID, hash)
}

// ─── Admin ────────────────────────────────────────────────────────────────────

func (a *App) AdminGetAllStudents(weekStart string) ([]StudentSummary, error) {
	if err := a.requireAdmin(); err != nil {
		return nil, err
	}
	users, err := dbListStudents(a.db)
	if err != nil {
		return nil, err
	}
	summaries := make([]StudentSummary, 0, len(users))
	for _, u := range users {
		wd, wt := dbTaskStats(a.db, u.ID, weekStart)
		ad, at := dbTaskStatsAll(a.db, u.ID)
		s := StudentSummary{
			ID:       u.ID,
			Name:     u.Name,
			Email:    u.Email,
			ExamName: u.ExamName,
			ExamDate: u.ExamDate,
		}
		if wt > 0 {
			s.WeeklyRate = float64(wd) / float64(wt) * 100
		}
		if at > 0 {
			s.TotalRate = float64(ad) / float64(at) * 100
		}
		summaries = append(summaries, s)
	}
	return summaries, nil
}

func (a *App) AdminGetStudentTasks(userID int64, weekStart string) ([]Task, error) {
	if err := a.requireAdmin(); err != nil {
		return nil, err
	}
	return dbGetTasks(a.db, userID, weekStart)
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func (a *App) requireLogin() error {
	if a.session == nil {
		return errors.New("로그인이 필요합니다")
	}
	return nil
}

func (a *App) requireAdmin() error {
	if a.session == nil {
		return errors.New("로그인이 필요합니다")
	}
	if a.session.Role != "admin" {
		return errors.New("관리자 권한이 필요합니다")
	}
	return nil
}

func toDTO(u *User) *UserDTO {
	return &UserDTO{
		ID:       u.ID,
		Name:     u.Name,
		Email:    u.Email,
		Role:     u.Role,
		ExamName: u.ExamName,
		ExamDate: u.ExamDate,
	}
}
