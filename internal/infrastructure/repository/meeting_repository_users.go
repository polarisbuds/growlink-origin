package repository

import (
	"fmt"
	"growlink/internal/domain/entity"

	"gorm.io/gorm"
)

func collectMeetingUserIDs(meetings []*entity.Meeting) []uint {
	seen := map[uint]struct{}{}
	add := func(id uint) {
		if id == 0 {
			return
		}
		seen[id] = struct{}{}
	}
	for _, m := range meetings {
		if m == nil {
			continue
		}
		if m.Pairing != nil {
			add(m.Pairing.MentorID)
			add(m.Pairing.MenteeID)
		}
		for i := range m.Sharers {
			add(m.Sharers[i].UserID)
		}
		for i := range m.MeetingComments {
			add(m.MeetingComments[i].UserID)
		}
		for i := range m.Answers {
			add(m.Answers[i].UserID)
			if m.Answers[i].AnswerComment != nil {
				add(m.Answers[i].AnswerComment.UserID)
			}
		}
	}
	ids := make([]uint, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	return ids
}

func (repo *MeetingRepository) attachMeetingUsersUnscoped(meetings []*entity.Meeting) error {
	ids := collectMeetingUserIDs(meetings)
	if len(ids) == 0 {
		return nil
	}
	users, err := gorm.G[entity.User](repo.unscoped).
		Where("id IN ?", ids).
		Scopes(func(stmt *gorm.Statement) { stmt.Unscoped = true }).
		Find(repo.ctx)
	if err != nil {
		return fmt.Errorf("面談関連ユーザの取得に失敗しました: %w", err)
	}
	byID := make(map[uint]entity.User, len(users))
	for _, u := range users {
		byID[u.ID] = u
	}
	for _, m := range meetings {
		if m == nil {
			continue
		}
		if m.Pairing != nil {
			if u, ok := byID[m.Pairing.MentorID]; ok {
				mentor := u
				m.Pairing.Mentor = &mentor
			}
			if u, ok := byID[m.Pairing.MenteeID]; ok {
				mentee := u
				m.Pairing.Mentee = &mentee
			}
		}
		for i := range m.Sharers {
			if u, ok := byID[m.Sharers[i].UserID]; ok {
				user := u
				m.Sharers[i].User = &user
			}
		}
		for i := range m.MeetingComments {
			if u, ok := byID[m.MeetingComments[i].UserID]; ok {
				user := u
				m.MeetingComments[i].User = &user
			}
		}
		for i := range m.Answers {
			if u, ok := byID[m.Answers[i].UserID]; ok {
				user := u
				m.Answers[i].User = &user
			}
			if m.Answers[i].AnswerComment != nil {
				commentUserID := m.Answers[i].AnswerComment.UserID
				if u, ok := byID[commentUserID]; ok {
					user := u
					m.Answers[i].AnswerComment.User = &user
				}
			}
		}
	}
	return nil
}

func (repo *MeetingRepository) attachUsersOnMeetingSlice(meetings []entity.Meeting) error {
	if len(meetings) == 0 {
		return nil
	}
	ptrs := make([]*entity.Meeting, len(meetings))
	for i := range meetings {
		ptrs[i] = &meetings[i]
	}
	return repo.attachMeetingUsersUnscoped(ptrs)
}
