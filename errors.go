package main

import "errors"

var (
	ErrRequiredFieldsMissing   = errors.New("모든 필드를 입력해주세요")
	ErrNameTooLong             = errors.New("이름이 너무 깁니다")
	ErrEmailTooLong            = errors.New("이메일이 너무 깁니다")
	ErrInvalidEmail            = errors.New("올바른 이메일 형식이 아닙니다")
	ErrPasswordTooShort        = errors.New("비밀번호는 10자 이상이어야 합니다")
	ErrPasswordComplexity     = errors.New("비밀번호는 문자와 숫자를 포함해야 합니다")
	ErrInvalidWeekStart        = errors.New("주 시작일 형식이 올바르지 않습니다")
	ErrWeekStartNotMonday      = errors.New("주 시작일은 월요일이어야 합니다")
	ErrInvalidDayIndex         = errors.New("요일 값이 올바르지 않습니다")
	ErrSubjectOrTopicRequired  = errors.New("과목과 학습 내용을 입력해주세요")
	ErrInputValueTooLong       = errors.New("입력값이 너무 깁니다")
	ErrTaskMinutesTooLong      = errors.New("학습 시간이 너무 깁니다")
	ErrExamNameTooLong         = errors.New("시험 이름이 너무 깁니다")
	ErrInvalidExamDate         = errors.New("시험 날짜 형식이 올바르지 않습니다")
	ErrEmailAlreadyExists      = errors.New("이미 사용 중인 이메일입니다")
	ErrInvalidCredentials      = errors.New("이메일 또는 비밀번호가 올바르지 않습니다")
	ErrAccountLocked           = errors.New("로그인 시도가 많아 잠시 후 다시 시도해주세요")
	ErrLoginRequired           = errors.New("로그인이 필요합니다")
	ErrAdminRequired           = errors.New("관리자 권한이 필요합니다")
	ErrInvalidTaskID           = errors.New("Task ID가 올바르지 않습니다")
	ErrInvalidUserID           = errors.New("사용자 ID가 올바르지 않습니다")
	ErrCurrentPasswordWrong    = errors.New("현재 비밀번호가 올바르지 않습니다")
	ErrNotFound                = errors.New("해당 데이터를 찾을 수 없습니다")
)
