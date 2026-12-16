package entity

import (
	"time"
)

type UserSession struct {
	Key   string           `json:"session_key"`
	Value UserSessionValue `json:"session_value"`
}

type UserSessionValue struct {
	JTI            string      `json:"jti"`
	CurrentPage    CurrentPage `json:"current_page"`
	LastActivateAt *time.Time  `json:"last_activate_at"`
}

type CurrentPage struct {
	Name         string  `json:"name"`
	QuestionUUID *string `json:"question_uuid"`
}