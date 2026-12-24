package redis_entity

import "time"

type TableCache[T any] struct {
	Data          []T       `json:"data"`
	LastUpdatedAt time.Time `json:"last_updated_at"`
	Hash          string    `json:"hash"`
}
