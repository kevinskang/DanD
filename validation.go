package main

import (
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode"
)

const (
	minPasswordLength = 10
	maxNameLength     = 80
	maxEmailLength    = 254
	maxExamNameLength = 120
	maxSubjectLength  = 80
	maxTopicLength    = 200
	maxGoalLength     = 500
	maxKeywordLength  = 300
	maxTaskMinutes    = 720
)

func normalizeRegistration(name, email, password string) (string, string, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	if name == "" || email == "" || password == "" {
		return "", "", errors.New("모든 필드를 입력해주세요")
	}
	if len([]rune(name)) > maxNameLength {
		return "", "", errors.New("이름이 너무 깁니다")
	}
	if len(email) > maxEmailLength {
		return "", "", errors.New("이메일이 너무 깁니다")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return "", "", errors.New("올바른 이메일 형식이 아닙니다")
	}
	if err := validatePassword(password); err != nil {
		return "", "", err
	}
	return name, email, nil
}

func validatePassword(password string) error {
	if len([]rune(password)) < minPasswordLength {
		return errors.New("비밀번호는 10자 이상이어야 합니다")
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
		return errors.New("비밀번호는 문자와 숫자를 포함해야 합니다")
	}
	return nil
}

func validateTaskInput(input *TaskInput) error {
	input.WeekStart = strings.TrimSpace(input.WeekStart)
	input.Subject = strings.TrimSpace(input.Subject)
	input.Topic = strings.TrimSpace(input.Topic)
	input.Goal = strings.TrimSpace(input.Goal)
	input.Keyword = strings.TrimSpace(input.Keyword)

	if !validDate(input.WeekStart) {
		return errors.New("주 시작일 형식이 올바르지 않습니다")
	}
	if input.DayIndex < 0 || input.DayIndex > 6 {
		return errors.New("요일 값이 올바르지 않습니다")
	}
	if input.Subject == "" || input.Topic == "" {
		return errors.New("과목과 학습 내용을 입력해주세요")
	}
	if len([]rune(input.Subject)) > maxSubjectLength ||
		len([]rune(input.Topic)) > maxTopicLength ||
		len([]rune(input.Goal)) > maxGoalLength ||
		len([]rune(input.Keyword)) > maxKeywordLength {
		return errors.New("입력값이 너무 깁니다")
	}
	if input.Minutes <= 0 {
		input.Minutes = 60
	}
	if input.Minutes > maxTaskMinutes {
		return errors.New("학습 시간이 너무 깁니다")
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
	if !validDate(strings.TrimSpace(weekStart)) {
		return errors.New("주 시작일 형식이 올바르지 않습니다")
	}
	return nil
}

func validateSettings(examName, examDate string) (string, string, error) {
	examName = strings.TrimSpace(examName)
	examDate = strings.TrimSpace(examDate)
	if len([]rune(examName)) > maxExamNameLength {
		return "", "", errors.New("시험 이름이 너무 깁니다")
	}
	if examDate != "" && !validDate(examDate) {
		return "", "", errors.New("시험 날짜 형식이 올바르지 않습니다")
	}
	return examName, examDate, nil
}

func validDate(value string) bool {
	if value == "" {
		return false
	}
	_, err := time.Parse("2006-01-02", value)
	return err == nil
}
