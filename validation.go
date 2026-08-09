package main

import (
	"strings"
	"time"
	"unicode"
)

const (
	minPasswordLength = 10
	maxEmailLength    = 254
	maxExamNameLength = 120
	maxSubjectLength  = 80
	maxTopicLength    = 200
	maxGoalLength     = 500
	maxKeywordLength  = 300
	maxTaskMinutes    = 720
)

func validatePassword(password string) error {
	if len([]rune(password)) < minPasswordLength {
		return ErrPasswordTooShort
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return ErrPasswordComplexity
	}
	return nil
}

func validateTaskInput(input *TaskInput) error {
	input.WeekStart = strings.TrimSpace(input.WeekStart)
	input.Subject = strings.TrimSpace(input.Subject)
	input.Topic = strings.TrimSpace(input.Topic)
	input.Goal = strings.TrimSpace(input.Goal)
	input.Keyword = strings.TrimSpace(input.Keyword)

	if err := validateWeekStart(input.WeekStart); err != nil {
		return err
	}
	if input.DayIndex < 0 || input.DayIndex > 6 {
		return ErrInvalidDayIndex
	}
	if input.Subject == "" || input.Topic == "" {
		return ErrSubjectOrTopicRequired
	}
	if len([]rune(input.Subject)) > maxSubjectLength ||
		len([]rune(input.Topic)) > maxTopicLength ||
		len([]rune(input.Goal)) > maxGoalLength ||
		len([]rune(input.Keyword)) > maxKeywordLength {
		return ErrInputValueTooLong
	}
	if input.Minutes <= 0 {
		input.Minutes = 60
	}
	if input.Minutes > maxTaskMinutes {
		return ErrTaskMinutesTooLong
	}
	return nil
}

func validateTask(task *Task) error {
	input := TaskInput{
		WeekStart: task.WeekStart,
		DayIndex:  task.DayIndex,
		Subject:   task.Subject,
		Topic:     task.Topic,
		Goal:      task.Goal,
		Keyword:   task.Keyword,
		Minutes:   task.Minutes,
	}
	if err := validateTaskInput(&input); err != nil {
		return err
	}
	task.WeekStart = input.WeekStart
	task.DayIndex = input.DayIndex
	task.Subject = input.Subject
	task.Topic = input.Topic
	task.Goal = input.Goal
	task.Keyword = input.Keyword
	task.Minutes = input.Minutes
	return nil
}

func validateWeekStart(weekStart string) error {
	t, err := parseDate(strings.TrimSpace(weekStart))
	if err != nil {
		return ErrInvalidWeekStart
	}
	if t.Weekday() != time.Monday {
		return ErrWeekStartNotMonday
	}
	return nil
}

func validateSettings(examName, examDate string) (string, string, error) {
	examName = strings.TrimSpace(examName)
	examDate = strings.TrimSpace(examDate)
	if len([]rune(examName)) > maxExamNameLength {
		return "", "", ErrExamNameTooLong
	}
	if examDate != "" && !validDate(examDate) {
		return "", "", ErrInvalidExamDate
	}
	return examName, examDate, nil
}

func parseDate(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, ErrInvalidWeekStart
	}
	return time.Parse("2006-01-02", value)
}

func validDate(value string) bool {
	if value == "" {
		return false
	}
	_, err := time.Parse("2006-01-02", value)
	return err == nil
}

