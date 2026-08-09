package main

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ─── Exam Repository ──────────────────────────────────────────────────────────

func dbGetActiveExam(db *gorm.DB, userID int64) (*Exam, error) {
	var e Exam
	if err := db.Where("user_id = ? AND is_active = 1", userID).First(&e).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

func dbCreateExam(db *gorm.DB, userID int64, title, targetDate string) (*Exam, error) {
	e := &Exam{
		UserID:     userID,
		Title:      title,
		TargetDate: targetDate,
		IsActive:   1,
	}
	if err := db.Create(e).Error; err != nil {
		return nil, err
	}
	return e, nil
}

func dbUpdateExam(db *gorm.DB, examID int64, title, targetDate string) error {
	return db.Model(&Exam{}).Where("id = ?", examID).Updates(map[string]interface{}{
		"title":       title,
		"target_date": targetDate,
	}).Error
}

// ─── Task Repository ──────────────────────────────────────────────────────────

func dbGetTasks(db *gorm.DB, examID int64, weekStart string) ([]Task, error) {
	var tasks []Task
	if err := db.Where("exam_id = ? AND week_start = ?", examID, weekStart).
		Order("day_index ASC, created_at ASC").
		Find(&tasks).Error; err != nil {
		return nil, err
	}
	if tasks == nil {
		tasks = []Task{}
	}
	return tasks, nil
}

func dbAddTask(db *gorm.DB, examID int64, inp TaskInput) (*Task, error) {
	now := time.Now().Format("2006-01-02T15:04:05")
	t := &Task{
		ID:        uuid.New().String(),
		ExamID:    examID,
		WeekStart: inp.WeekStart,
		DayIndex:  inp.DayIndex,
		Subject:   inp.Subject,
		Topic:     inp.Topic,
		Goal:      inp.Goal,
		Keyword:   inp.Keyword,
		Minutes:   inp.Minutes,
		Done:      false,
		CreatedAt: now,
	}
	if err := db.Create(t).Error; err != nil {
		return nil, err
	}
	return t, nil
}

func dbUpdateTask(db *gorm.DB, t Task) error {
	return db.Model(&Task{}).Where("id = ? AND exam_id = ?", t.ID, t.ExamID).Updates(map[string]interface{}{
		"week_start": t.WeekStart,
		"day_index":  t.DayIndex,
		"subject":    t.Subject,
		"topic":      t.Topic,
		"goal":       t.Goal,
		"keyword":    t.Keyword,
		"minutes":    t.Minutes,
		"done":       t.Done,
	}).Error
}

func dbToggleTask(db *gorm.DB, id string, examID int64) (*Task, error) {
	var t Task
	if err := db.Where("id = ? AND exam_id = ?", id, examID).First(&t).Error; err != nil {
		return nil, err
	}
	t.Done = !t.Done
	if err := db.Save(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func dbDeleteTask(db *gorm.DB, id string, examID int64) error {
	return db.Where("id = ? AND exam_id = ?", id, examID).Delete(&Task{}).Error
}

