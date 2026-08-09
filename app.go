package main

import (
	"context"
	"strings"
	"sync"
	"gorm.io/gorm"
)

type App struct {
	ctx     context.Context
	db      *gorm.DB
	mu      sync.RWMutex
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
}

// ─── Auth ─────────────────────────────────────────────────────────────────────

func (a *App) CheckInitialSetup() bool {
	exists, err := dbCheckAnyUserExists(a.db)
	if err != nil {
		return false
	}
	return !exists
}

func (a *App) SetupUser(email, password, examTitle, examTargetDate string) (*UserDTO, error) {
	if !a.CheckInitialSetup() {
		return nil, ErrEmailAlreadyExists // Already setup
	}
	
	email = strings.ToLower(strings.TrimSpace(email))
	hash, err := hashPassword(password)
	if err != nil {
		return nil, err
	}
	
	u, err := dbCreateUser(a.db, email, hash)
	if err != nil {
		return nil, err
	}
	
	_, err = dbCreateExam(a.db, u.ID, examTitle, examTargetDate)
	if err != nil {
		return nil, err
	}

	dto := toDTO(u)
	a.setSession(dto)
	return dto, nil
}

func (a *App) Login(password string) (*UserDTO, error) {
	// 1인 사용자 기준 첫 번째 사용자 조회
	u, err := dbGetUserByID(a.db, 1)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !checkPassword(u.PasswordHash, password) {
		return nil, ErrInvalidCredentials
	}

	dto := toDTO(u)
	a.setSession(dto)
	return dto, nil
}

func (a *App) Logout() {
	a.clearSession()
}

func (a *App) GetCurrentUser() *UserDTO {
	return a.currentSession()
}

// ─── Exams ────────────────────────────────────────────────────────────────────

func (a *App) GetActiveExam() (*ExamDTO, error) {
	user, err := a.requireLogin()
	if err != nil {
		return nil, err
	}
	e, err := dbGetActiveExam(a.db, user.ID)
	if err != nil {
		return nil, err
	}
	return &ExamDTO{
		ID:         e.ID,
		Title:      e.Title,
		TargetDate: e.TargetDate,
		IsActive:   e.IsActive == 1,
	}, nil
}

func (a *App) UpdateExam(examID int64, title, targetDate string) error {
	_, err := a.requireLogin()
	if err != nil {
		return err
	}
	return dbUpdateExam(a.db, examID, title, targetDate)
}

// ─── Tasks ────────────────────────────────────────────────────────────────────

func (a *App) GetTasks(examID int64, weekStart string) ([]Task, error) {
	_, err := a.requireLogin()
	if err != nil {
		return nil, err
	}
	return dbGetTasks(a.db, examID, strings.TrimSpace(weekStart))
}

func (a *App) AddTask(input TaskInput) (*Task, error) {
	_, err := a.requireLogin()
	if err != nil {
		return nil, err
	}
	return dbAddTask(a.db, input.ExamID, input)
}

func (a *App) UpdateTask(task Task) error {
	_, err := a.requireLogin()
	if err != nil {
		return err
	}
	return dbUpdateTask(a.db, task)
}

func (a *App) DeleteTask(id string, examID int64) error {
	_, err := a.requireLogin()
	if err != nil {
		return err
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return ErrInvalidTaskID
	}
	return dbDeleteTask(a.db, id, examID)
}

func (a *App) ToggleTask(id string, examID int64) (*Task, error) {
	_, err := a.requireLogin()
	if err != nil {
		return nil, err
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, ErrInvalidTaskID
	}
	return dbToggleTask(a.db, id, examID)
}

// ─── Settings ─────────────────────────────────────────────────────────────────

func (a *App) ChangePassword(currentPassword, newPassword string) error {
	user, err := a.requireLogin()
	if err != nil {
		return err
	}
	u, err := dbGetUserByID(a.db, user.ID)
	if err != nil {
		return err
	}
	if !checkPassword(u.PasswordHash, currentPassword) {
		return ErrCurrentPasswordWrong
	}
	hash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	return dbUpdatePassword(a.db, user.ID, hash)
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func (a *App) requireLogin() (*UserDTO, error) {
	user := a.currentSession()
	if user == nil {
		return nil, ErrLoginRequired
	}
	return user, nil
}

func toDTO(u *User) *UserDTO {
	return &UserDTO{
		ID:    u.ID,
		Email: u.Email,
	}
}

func (a *App) setSession(user *UserDTO) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.session = user
}

func (a *App) clearSession() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.session = nil
}

func (a *App) currentSession() *UserDTO {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.session == nil {
		return nil
	}
	user := *a.session
	return &user
}

