package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"time"
)

type App struct {
	ctx     context.Context
	db      *sql.DB
	mu      sync.RWMutex
	session *UserDTO
}

const (
	maxLoginFailures = 5
	loginLockout     = 15 * time.Minute
)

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
	var err error
	name, email, err = normalizeRegistration(name, email, password)
	if err != nil {
		return nil, err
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
	a.setSession(dto)
	return dto, nil
}

func (a *App) Login(email, password string) (*UserDTO, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	u, err := dbGetUserByEmail(a.db, email)
	if err != nil {
		return nil, errors.New("이메일 또는 비밀번호가 올바르지 않습니다")
	}
	if locked, err := loginLocked(u); err != nil {
		return nil, err
	} else if locked {
		return nil, errors.New("로그인 시도가 많아 잠시 후 다시 시도해주세요")
	}
	if !checkPassword(u.PasswordHash, password) {
		lockedUntil := ""
		if u.FailedLoginCount+1 >= maxLoginFailures {
			lockedUntil = time.Now().Add(loginLockout).Format(time.RFC3339)
		}
		if err := dbRecordLoginFailure(a.db, u.ID, lockedUntil); err != nil {
			return nil, err
		}
		return nil, errors.New("이메일 또는 비밀번호가 올바르지 않습니다")
	}
	if err := dbResetLoginFailures(a.db, u.ID); err != nil {
		return nil, err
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

// ─── Tasks ────────────────────────────────────────────────────────────────────

func (a *App) GetTasks(weekStart string) ([]Task, error) {
	user, err := a.requireLogin()
	if err != nil {
		return nil, err
	}
	if err := validateWeekStart(weekStart); err != nil {
		return nil, err
	}
	return dbGetTasks(a.db, user.ID, strings.TrimSpace(weekStart))
}

func (a *App) AddTask(input TaskInput) (*Task, error) {
	user, err := a.requireLogin()
	if err != nil {
		return nil, err
	}
	if err := validateTaskInput(&input); err != nil {
		return nil, err
	}
	return dbAddTask(a.db, user.ID, input)
}

func (a *App) UpdateTask(task Task) error {
	user, err := a.requireLogin()
	if err != nil {
		return err
	}
	if err := validateTask(&task); err != nil {
		return err
	}
	task.UserID = user.ID
	return dbUpdateTask(a.db, task)
}

func (a *App) DeleteTask(id string) error {
	user, err := a.requireLogin()
	if err != nil {
		return err
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("Task ID가 올바르지 않습니다")
	}
	return dbDeleteTask(a.db, id, user.ID)
}

func (a *App) ToggleTask(id string) (*Task, error) {
	user, err := a.requireLogin()
	if err != nil {
		return nil, err
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("Task ID가 올바르지 않습니다")
	}
	return dbToggleTask(a.db, id, user.ID)
}

// ─── Settings ─────────────────────────────────────────────────────────────────

func (a *App) GetSettings() (*UserSettings, error) {
	user, err := a.requireLogin()
	if err != nil {
		return nil, err
	}
	return &UserSettings{
		ExamName: user.ExamName,
		ExamDate: user.ExamDate,
	}, nil
}

func (a *App) SaveSettings(examName, examDate string) error {
	user, err := a.requireLogin()
	if err != nil {
		return err
	}
	examName, examDate, err = validateSettings(examName, examDate)
	if err != nil {
		return err
	}
	if err := dbUpdateSettings(a.db, user.ID, examName, examDate); err != nil {
		return err
	}
	a.updateSessionSettings(examName, examDate)
	return nil
}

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
		return errors.New("현재 비밀번호가 올바르지 않습니다")
	}
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	hash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	return dbUpdatePassword(a.db, user.ID, hash)
}

// ─── Admin ────────────────────────────────────────────────────────────────────

func (a *App) AdminGetAllStudents(weekStart string) ([]StudentSummary, error) {
	if _, err := a.requireAdmin(); err != nil {
		return nil, err
	}
	if err := validateWeekStart(weekStart); err != nil {
		return nil, err
	}
	weekStart = strings.TrimSpace(weekStart)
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
	if _, err := a.requireAdmin(); err != nil {
		return nil, err
	}
	if userID <= 0 {
		return nil, errors.New("사용자 ID가 올바르지 않습니다")
	}
	if err := validateWeekStart(weekStart); err != nil {
		return nil, err
	}
	return dbGetTasks(a.db, userID, strings.TrimSpace(weekStart))
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func (a *App) requireLogin() (*UserDTO, error) {
	user := a.currentSession()
	if user == nil {
		return nil, errors.New("로그인이 필요합니다")
	}
	return user, nil
}

func (a *App) requireAdmin() (*UserDTO, error) {
	user, err := a.requireLogin()
	if err != nil {
		return nil, err
	}
	if user.Role != "admin" {
		return nil, errors.New("관리자 권한이 필요합니다")
	}
	return user, nil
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

func (a *App) updateSessionSettings(examName, examDate string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session != nil {
		a.session.ExamName = examName
		a.session.ExamDate = examDate
	}
}

func loginLocked(user *User) (bool, error) {
	if user.LockedUntil == "" {
		return false, nil
	}
	until, err := time.Parse(time.RFC3339, user.LockedUntil)
	if err != nil {
		return false, nil
	}
	return time.Now().Before(until), nil
}
