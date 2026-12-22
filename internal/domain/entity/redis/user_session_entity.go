package redis_entity

import (
	"time"
)

type UserSession struct {
	JTI       string    `json:"jti"`
	LoginedAt time.Time `json:"logined_at"`
}
