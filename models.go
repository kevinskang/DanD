package main

// ─── Domain types ────────────────────────────────────────────────────────────

type User struct {
	ID               int64
	Name             string
	Email            string
	PasswordHash     string
	Role             string
	ExamName         string
	ExamDate         string
	FailedLoginCount int
	LockedUntil      string
	CreatedAt        string
}

type UserDTO struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	ExamName string `json:"examName"`
	ExamDate string `json:"examDate"`
}

type Task struct {
	ID        string `json:"id"`
	UserID    int64  `json:"userId"`
	WeekStart string `json:"weekStart"`
	DayIndex  int    `json:"day"`
	Subject   string `json:"subject"`
	Topic     string `json:"topic"`
	Goal      string `json:"goal"`
	Keyword   string `json:"keyword"`
	Minutes   int    `json:"minutes"`
	Done      bool   `json:"done"`
	CreatedAt string `json:"createdAt"`
}

type TaskInput struct {
	WeekStart string `json:"weekStart"`
	DayIndex  int    `json:"day"`
	Subject   string `json:"subject"`
	Topic     string `json:"topic"`
	Goal      string `json:"goal"`
	Keyword   string `json:"keyword"`
	Minutes   int    `json:"minutes"`
}

type StudentSummary struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Email      string  `json:"email"`
	ExamName   string  `json:"examName"`
	ExamDate   string  `json:"examDate"`
	WeeklyRate float64 `json:"weeklyRate"`
	TotalRate  float64 `json:"totalRate"`
}

type UserSettings struct {
	ExamName string `json:"examName"`
	ExamDate string `json:"examDate"`
}
