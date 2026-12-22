package repository

import (
	"context"
	"fmt"
	"growlink/internal/domain/entity"
	"growlink/internal/domain/valueobject"
	"growlink/internal/shared/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MeetingRepository struct {
	ctx      context.Context
	db       *gorm.DB
	unscoped *gorm.DB
}

func NewMeetingRepository(ctx context.Context, dp *gorm.DB) *MeetingRepository {
	return &MeetingRepository{ctx: ctx, db: dp, unscoped: dp.Session(&gorm.Session{
		PropagateUnscoped: true,
	})}
}

func preloadNone(_ gorm.PreloadBuilder) error {
	return nil
}

func preloadAll(chain gorm.ChainInterface[entity.Meeting]) gorm.ChainInterface[entity.Meeting] {
	return chain.
		Preload("Template", preloadNone).
		Preload("Template.Topics", preloadNone).
		Preload("Pairing", preloadNone).
		Preload("Pairing.Mentor", preloadNone).
		Preload("Pairing.Mentee", preloadNone).
		Preload("Answers", preloadNone).
		Preload("Answers.AnswerComment", preloadNone).
		Preload("Answers.AnswerComment.User", preloadNone).
		Preload("MeetingComments", preloadNone).
		Preload("MeetingComments.User", preloadNone).
		Preload("Sharers", func(db gorm.PreloadBuilder) error {
			db.Where("deleted_at IS NULL")
			return nil
		}).
		Preload("Sharers.User", preloadNone)
}

func preloadBasic(chain gorm.ChainInterface[entity.Meeting]) gorm.ChainInterface[entity.Meeting] {
	return chain.
		Preload("Template", preloadNone).
		Preload("Pairing", preloadNone).
		Preload("Pairing.Mentor", preloadNone).
		Preload("Pairing.Mentee", preloadNone).
		Preload("Pairing.Mentee.DepartmentMembers", preloadNone).
		Preload("Pairing.Mentee.DepartmentMembers.Department", preloadNone).
		Preload("Pairing.Mentee.TeamMembers", preloadNone).
		Preload("Pairing.Mentee.TeamMembers.Team", preloadNone).
		Preload("Pairing.Mentee.TeamMembers.Team.Department", preloadNone)
}

func (repo *MeetingRepository) GetAll() (ret0 []entity.Meeting, err error) {
	meetings, err := preloadBasic(gorm.G[entity.Meeting](repo.db).Order("id DESC")).Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("ミーティング情報の全取得に失敗しました: %w", err)
	}
	if err = repo.attachUsersOnMeetingSlice(meetings); err != nil {
		return nil, err
	}
	return meetings, nil
}

func (repo *MeetingRepository) GetByID(id uint) (ret0 *entity.Meeting, err error) {
	meeting, err := preloadAll(gorm.G[entity.Meeting](repo.unscoped).Scopes(func(stmt *gorm.Statement) { stmt.Unscoped = true }).Order("id DESC")).
		Where("id = ?", id).
		First(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("ミーディング情報のID指定取得に失敗しました: %w", err)
	}
	if err = repo.attachMeetingUsersUnscoped([]*entity.Meeting{&meeting}); err != nil {
		return nil, err
	}
	return &meeting, nil
}

func (repo *MeetingRepository) GetByIDs(ids []uint) (ret0 []entity.Meeting, err error) {
	meetings, err := preloadAll(gorm.G[entity.Meeting](repo.unscoped).Scopes(func(stmt *gorm.Statement) { stmt.Unscoped = true }).Order("id DESC")).
		Where("id IN ?", ids).
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("ミーディング情報のID指定取得に失敗しました: %w", err)
	}
	if err = repo.attachUsersOnMeetingSlice(meetings); err != nil {
		return nil, err
	}
	return meetings, nil
}

func (repo *MeetingRepository) GetByUUID(uuid uuid.UUID) (ret0 *entity.Meeting, err error) {
	meeting, err := preloadAll(gorm.G[entity.Meeting](repo.unscoped).Scopes(func(stmt *gorm.Statement) {
		stmt.Unscoped = true
	}).Order("id DESC")).
		Where("uuid = ?", uuid.String()).
		First(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("ミーディング情報のID指定取得に失敗しました: %w", err)
	}
	if err = repo.attachMeetingUsersUnscoped([]*entity.Meeting{&meeting}); err != nil {
		return nil, err
	}
	return &meeting, nil
}

func (repo *MeetingRepository) GetByUUIDs(uuids []uuid.UUID) (ret0 []entity.Meeting, err error) {
	meetingUUIDs := make([]string, len(uuids))
	for idx, id := range uuids {
		meetingUUIDs[idx] = id.String()
	}

	meetings, err := preloadAll(gorm.G[entity.Meeting](repo.db).Order("id DESC")).
		Where("uuid IN ?", meetingUUIDs).
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("ミーディング情報のID指定取得に失敗しました: %w", err)
	}
	if err = repo.attachUsersOnMeetingSlice(meetings); err != nil {
		return nil, err
	}
	return meetings, nil
}

func (repo *MeetingRepository) GetByPairingID(pairingID uint) (ret0 []entity.Meeting, err error) {
	meetings, err := gorm.G[entity.Meeting](repo.db).
		Scopes(func(stmt *gorm.Statement) {
			stmt.Unscoped = true
		}).
		Where("pairing_id = ?", pairingID).
		Order("id ASC").
		Preload("Pairing", nil).
		Preload("Pairing.Mentor", nil).
		Preload("Pairing.Mentee", nil).
		Preload("Template", nil).
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("ペアリングID指定でのペアリング情報取得に失敗しました: %w", err)
	}
	if err = repo.attachUsersOnMeetingSlice(meetings); err != nil {
		return nil, err
	}
	return meetings, nil
}

func (repo *MeetingRepository) GetByPairingIDs(pairingIDs []uint) (ret0 []entity.Meeting, err error) {
	meetings, err := gorm.G[entity.Meeting](repo.db).
		Where("pairing_id IN ?", pairingIDs).
		Order("id ASC").
		Preload("Pairing", nil).
		Preload("Pairing.Mentor", nil).
		Preload("Pairing.Mentee", nil).
		Preload("Template", nil).
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("ペアリングID指定でのペアリング情報取得に失敗しました: %w", err)
	}
	if err = repo.attachUsersOnMeetingSlice(meetings); err != nil {
		return nil, err
	}
	return meetings, nil
}

func (repo *MeetingRepository) GetByPairingIDsByMonth(pairingIDs []uint, month time.Time) (ret0 []entity.Meeting, err error) {
	if len(pairingIDs) == 0 {
		return []entity.Meeting{}, nil
	}
	loc := month.Location()
	monthStart := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, loc)
	monthEnd := monthStart.AddDate(0, 1, 0)

	meetings, err := gorm.G[entity.Meeting](repo.db).
		Where("pairing_id IN ?", pairingIDs).
		Where("scheduled_at >= ? AND scheduled_at < ?", monthStart, monthEnd).
		Order("id ASC").
		Preload("Pairing", nil).
		Preload("Pairing.Mentor", nil).
		Preload("Pairing.Mentee", nil).
		Preload("Template", nil).
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("ペアリングID指定でのペアリング情報取得に失敗しました: %w", err)
	}
	if err = repo.attachUsersOnMeetingSlice(meetings); err != nil {
		return nil, err
	}
	return meetings, nil
}

func (repo *MeetingRepository) GetBetweenDates(from, to time.Time) (ret0 []entity.Meeting, err error) {
	f := from
	t := to
	if from.After(to) {
		f = to
		t = from
	}

	baseFrom := utils.GetStartOfDay(f)
	baseTo := utils.GetEndOfDay(t)

	meetings, err := preloadBasic(gorm.G[entity.Meeting](repo.db).Order("id DESC")).
		Where("scheduled_at BETWEEN ? AND ? ", baseFrom, baseTo).
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("ミーティング情報の日付指定取得に失敗しました: %w", err)
	}
	if err = repo.attachUsersOnMeetingSlice(meetings); err != nil {
		return nil, err
	}
	return meetings, nil
}

func (repo *MeetingRepository) Create(meeting *entity.Meeting) (ret0 *entity.Meeting, err error) {
	if err = gorm.G[entity.Meeting](repo.db).Create(repo.ctx, meeting); err != nil {
		return nil, fmt.Errorf("ミーティングの新規追加に失敗しました: %w", err)
	}
	return meeting, nil
}

func (repo *MeetingRepository) Update(meetingID uint, meeting *entity.Meeting) (err error) {
	if _, err = gorm.G[entity.Meeting](repo.db).Where("id = ?", meetingID).Omit(clause.Associations).Updates(repo.ctx, *meeting); err != nil {
		return fmt.Errorf("ミーティングデータの更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *MeetingRepository) UpdateStatus(meetingID uint, status valueobject.MeetingStatus) (err error) {
	if _, err = gorm.G[entity.Meeting](repo.db).Where("id = ?", meetingID).Update(repo.ctx, "status", status); err != nil {
		return fmt.Errorf("ミーティングステータスの更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *MeetingRepository) UpdateTemplate(meetingID, templateID uint) (err error) {
	if _, err = gorm.G[entity.Meeting](repo.db).Where("id = ?", meetingID).Update(repo.ctx, "template_id", templateID); err != nil {
		return fmt.Errorf("使用するテンプレートの更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *MeetingRepository) UpdatePairing(meetingID, pairingID uint) (err error) {
	if _, err = gorm.G[entity.Meeting](repo.db).Where("id = ?", meetingID).Update(repo.ctx, "pairing_id", pairingID); err != nil {
		return fmt.Errorf("ペアリングの更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *MeetingRepository) UpdateImplementDate(meetingID uint, implementDate time.Time) (err error) {
	if _, err = gorm.G[entity.Meeting](repo.db).Where("id = ?", meetingID).Update(repo.ctx, "scheduled_at", implementDate); err != nil {
		return fmt.Errorf("実施予定日の更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *MeetingRepository) UpdateImplementedAt(meetingID uint, implementedAt time.Time) (err error) {
	if _, err = gorm.G[entity.Meeting](repo.db).Where("id = ?", meetingID).Update(repo.ctx, "implemented_at", implementedAt); err != nil {
		return fmt.Errorf("実施日の更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *MeetingRepository) CompleteMeeting(meetingID uint, implementedAt time.Time) (err error) {
	err = repo.db.WithContext(repo.ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := gorm.G[entity.Meeting](tx).Where("id = ?", meetingID).Update(repo.ctx, "status", valueobject.MeetingStatusDone); err != nil {
			return err
		}
		if _, err := gorm.G[entity.Meeting](tx).Where("id = ?", meetingID).Update(repo.ctx, "implemented_at", implementedAt); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("面談の完了更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *MeetingRepository) GetMeetingIDsBySharerUserID(userID uint) (ret0 []uint, err error) {
	sharers, err := gorm.G[entity.MeetingSharer](repo.db).
		Where("user_id = ?", userID).
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("ミーティング共有者の取得に失敗しました: %w", err)
	}
	ids := make([]uint, len(sharers))
	for idx, s := range sharers {
		ids[idx] = s.MeetingID
	}
	return ids, nil
}

func (repo *MeetingRepository) ReplaceSharers(meetingID uint, userIDs []uint) (err error) {
	want := map[uint]struct{}{}
	for _, uid := range userIDs {
		if uid == 0 {
			continue
		}
		want[uid] = struct{}{}
	}

	err = repo.db.WithContext(repo.ctx).Transaction(func(tx *gorm.DB) error {
		return replaceSharersOnTx(repo.ctx, tx, meetingID, want)
	})
	if err != nil {
		return fmt.Errorf("ミーティング共有者の更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *MeetingRepository) Delete(meetingIDs ...uint) (err error) {
	if len(meetingIDs) == 0 {
		return nil
	}

	if _, err = gorm.G[entity.Meeting](repo.db).Where("id IN ?", meetingIDs).Delete(repo.ctx); err != nil {
		return fmt.Errorf("ミーティングの削除に失敗しました: %w", err)
	}
	return nil
}

func (repo *MeetingRepository) Deletes(meetingIDs []uint) (err error) {
	if len(meetingIDs) == 0 {
		return nil
	}
	err = repo.db.WithContext(repo.ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := gorm.G[entity.Meeting](tx).Where("id IN ?", meetingIDs).Delete(repo.ctx); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("ミーティングの削除に失敗しました: %w", err)
	}
	return nil
}

func (repo *MeetingRepository) UpdateTemplates(meetingIDs []uint, templateID uint) (err error) {
	if len(meetingIDs) == 0 {
		return nil
	}
	err = repo.db.WithContext(repo.ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := gorm.G[entity.Meeting](tx).Where("id IN ?", meetingIDs).Update(repo.ctx, "template_id", templateID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("使用するテンプレートの更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *MeetingRepository) UpdateImplementDates(meetingIDs []uint, implementDate time.Time) (err error) {
	if len(meetingIDs) == 0 {
		return nil
	}
	err = repo.db.WithContext(repo.ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := gorm.G[entity.Meeting](tx).Where("id IN ?", meetingIDs).Update(repo.ctx, "scheduled_at", implementDate); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("実施予定日の更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *MeetingRepository) ClearImplementDateByUUIDs(meetingIDs []uint) (err error) {
	if len(meetingIDs) == 0 {
		return nil
	}
	err = repo.db.WithContext(repo.ctx).Transaction(func(tx *gorm.DB) error {
		meetings, err := gorm.G[entity.Meeting](tx).Where("id IN ?", meetingIDs).Find(repo.ctx)
		if err != nil {
			return err
		}
		for idx := range meetings {
			monthStart := utils.MonthStart(meetings[idx].ScheduledAt.In(time.Local))
			if _, err := gorm.G[entity.Meeting](tx).Where("id = ?", meetings[idx].ID).Update(repo.ctx, "scheduled_at", monthStart); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("実施予定日の更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *MeetingRepository) ReplaceSharersBulk(meetingIDs []uint, userIDs []uint) (err error) {
	if len(meetingIDs) == 0 {
		return nil
	}
	want := map[uint]struct{}{}
	for _, uid := range userIDs {
		if uid == 0 {
			continue
		}
		want[uid] = struct{}{}
	}
	err = repo.db.WithContext(repo.ctx).Transaction(func(tx *gorm.DB) error {
		for _, meetingID := range meetingIDs {
			if err := replaceSharersOnTx(repo.ctx, tx, meetingID, want); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("ミーティング共有者の更新に失敗しました: %w", err)
	}
	return nil
}

func replaceSharersOnTx(ctx context.Context, tx *gorm.DB, meetingID uint, want map[uint]struct{}) error {
	existing, err := gorm.G[entity.MeetingSharer](tx).
		Where("meeting_id = ?", meetingID).
		Find(ctx)
	if err != nil {
		return err
	}
	have := map[uint]struct{}{}
	for _, row := range existing {
		have[row.UserID] = struct{}{}
		if _, ok := want[row.UserID]; !ok {
			if _, err = gorm.G[entity.MeetingSharer](tx).Where("id = ?", row.ID).Delete(ctx); err != nil {
				return err
			}
		}
	}
	for uid := range want {
		if _, ok := have[uid]; ok {
			continue
		}
		sharer := entity.MeetingSharer{MeetingID: meetingID, UserID: uid}
		if err = gorm.G[entity.MeetingSharer](tx).Create(ctx, &sharer); err != nil {
			return err
		}
	}
	return nil
}
