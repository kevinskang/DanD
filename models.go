package main

// ─── Domain types ────────────────────────────────────────────────────────────

type User struct {
	ID           int64  `gorm:"primaryKey;autoIncrement"`
	Email        string `gorm:"uniqueIndex;not null"`
	PasswordHash string `gorm:"not null"`
	CreatedAt    string `gorm:"autoCreateTime"`
}

type Exam struct {
	ID         int64  `gorm:"primaryKey;autoIncrement"`
	UserID     int64  `gorm:"not null;default:1"`
	Title      string `gorm:"not null"`
	TargetDate string `gorm:"not null"`
	IsActive   int    `gorm:"not null;default:1"`
	CreatedAt  string `gorm:"autoCreateTime"`
}

type Task struct {
	ID        string `gorm:"primaryKey;type:varchar(36)" json:"id"`
	ExamID    int64  `gorm:"not null;index" json:"examId"`
	WeekStart string `gorm:"not null;index" json:"weekStart"`
	DayIndex  int    `gorm:"not null" json:"day"`
	Subject   string `gorm:"not null" json:"subject"`
	Topic     string `gorm:"not null" json:"topic"`
	Goal      string `gorm:"not null;default:''" json:"goal"`
	Keyword   string `gorm:"not null;default:''" json:"keyword"`
	Minutes   int    `gorm:"not null;default:60" json:"minutes"`
	Done      bool   `gorm:"not null;default:false" json:"done"`
	CreatedAt string `gorm:"autoCreateTime" json:"createdAt"`
}

type TaskInput struct {
	ExamID    int64  `json:"examId"`
	WeekStart string `json:"weekStart"`
	DayIndex  int    `json:"day"`
	Subject   string `json:"subject"`
	Topic     string `json:"topic"`
	Goal      string `json:"goal"`
	Keyword   string `json:"keyword"`
	Minutes   int    `json:"minutes"`
}

type UserDTO struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

type ExamDTO struct {
	ID         int64  `json:"id"`
	Title      string `json:"title"`
	TargetDate string `json:"targetDate"`
	IsActive   bool   `json:"isActive"`
}

