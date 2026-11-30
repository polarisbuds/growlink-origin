package entity

import "time"

type DownloadKind int

const (
	DownloadKindAll DownloadKind = iota + 1
	DownloadKindDate
	DownloadKindRange
)

type DownloadTicket struct {
	Key       string
	Password  string
	UserUUID  string
	Kind      DownloadKind
	From      time.Time
	To        time.Time
	Types     []string
	ExpiresAt time.Time
	Filename  string
}
