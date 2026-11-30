package log_usecase

import (
	"crypto/rand"
	"time"

	"growlink/internal/domain/entity"

	"github.com/google/uuid"
)

const ticketTTL = 10 * time.Minute

const passwordLen = 12

func (uc *LogUsecase) issueTicket(userUUID string, filter issueFilter) *IssueResult {
	uc.cleanupExpiredTickets()
	key := uuid.NewString()
	password := genPassword()
	types := make([]string, len(filter.types))
	for i := range filter.types {
		types[i] = filter.types[i]
	}
	ticket := entity.DownloadTicket{
		Key:       key,
		Password:  password,
		UserUUID:  userUUID,
		Kind:      filter.kind,
		From:      filter.from,
		To:        filter.to,
		Types:     types,
		ExpiresAt: time.Now().Add(ticketTTL),
		Filename:  filter.filename,
	}
	uc.mu.Lock()
	uc.tickets[key] = ticket
	uc.mu.Unlock()
	return &IssueResult{DownloadKey: key, Password: password, Filename: filter.filename}
}

func (uc *LogUsecase) lookupTicket(key, userUUID string) (entity.DownloadTicket, error) {
	uc.cleanupExpiredTickets()
	uc.mu.Lock()
	ticket, ok := uc.tickets[key]
	uc.mu.Unlock()
	if !ok {
		return entity.DownloadTicket{}, notFound("ダウンロードキーが無効です")
	}
	if ticket.UserUUID != userUUID {
		return entity.DownloadTicket{}, badRequest("ダウンロードキーにアクセスできません")
	}
	if time.Now().After(ticket.ExpiresAt) {
		return entity.DownloadTicket{}, notFound("ダウンロードキーの有効期限が切れています")
	}
	return ticket, nil
}

func (uc *LogUsecase) deleteTicket(key string) {
	uc.mu.Lock()
	delete(uc.tickets, key)
	uc.mu.Unlock()
}

func (uc *LogUsecase) cleanupExpiredTickets() {
	now := time.Now()
	uc.mu.Lock()
	for key, ticket := range uc.tickets {
		if now.After(ticket.ExpiresAt) {
			delete(uc.tickets, key)
		}
	}
	uc.mu.Unlock()
}

func genPassword() string {
	text := rand.Text()
	if len(text) < passwordLen {
		text += rand.Text()
	}
	return text[:passwordLen]
}
