package periodic_meeting_ignore_usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	logutils "growlink/internal/shared/logUtils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrDescriptionEmpty       = errors.New("説明を入力してください")
	ErrIgnoredAtFromEmpty     = errors.New("除外開始日時を指定してください")
	ErrIgnoredAtToEmpty       = errors.New("除外終了日時を指定してください")
	ErrIgnoredAtRangeInvert   = errors.New("除外開始日時は除外終了日時以前にしてください")
	ErrCreatedByUserIDInvalid = errors.New("作成者を指定してください")
)

type IgnoreSettingOutput struct {
	UUID            string    `json:"uuid"`
	Description     string    `json:"description"`
	IgnoredAtFrom   time.Time `json:"ignoredAtFrom"`
	IgnoredAtTo     time.Time `json:"ignoredAtTo"`
	CreatedByUserID   uint      `json:"createdByUserId"`
	CreatedByUserUUID string    `json:"createdByUserUuid"`
	CreatedByUserName string    `json:"createdByUserName"`
	CreatedAt         time.Time `json:"createdAt"`
}

type CreateIgnoreSettingInput struct {
	Description   string    `json:"description"`
	IgnoredAtFrom time.Time `json:"ignoredAtFrom"`
	IgnoredAtTo   time.Time `json:"ignoredAtTo"`
}

type PeriodicMeetingIgnore struct {
	repo     repository_interface.PeriodicaryCreateMeetingIgnoreSettingRepository
	userRepo repository_interface.UserRepository
}

func NewPeriodicMeetingIgnore(
	repo repository_interface.PeriodicaryCreateMeetingIgnoreSettingRepository,
	userRepo repository_interface.UserRepository,
) *PeriodicMeetingIgnore {
	return &PeriodicMeetingIgnore{repo: repo, userRepo: userRepo}
}

func (uc *PeriodicMeetingIgnore) List() (ret0 []IgnoreSettingOutput, err error) {
	const op = "periodic_meeting_ignore_usecase.List"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op)
	defer func() {
		done(err)
	}()
	rows, err := uc.repo.GetAll()
	if err != nil {
		return nil, err
	}
	return uc.rowsToOutput(rows)
}

func (uc *PeriodicMeetingIgnore) GetByUUID(settingUUID uuid.UUID) (ret0 *IgnoreSettingOutput, err error) {
	const op = "periodic_meeting_ignore_usecase.GetByUUID"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.String("setting_uuid", settingUUID.String()),
	)
	defer func() {
		done(err)
	}()
	row, err := uc.repo.GetByUUID(settingUUID)
	if err != nil {
		return nil, err
	}
	outs, err := uc.rowsToOutput([]entity.PeriodicaryCreateMeetingIgnoreSetting{*row})
	if err != nil || len(outs) == 0 {
		return nil, err
	}
	return &outs[0], nil
}

func (uc *PeriodicMeetingIgnore) GetByUUIDs(uuids []uuid.UUID) (ret0 []IgnoreSettingOutput, err error) {
	const op = "periodic_meeting_ignore_usecase.GetByUUIDs"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op)
	defer func() {
		done(err)
	}()
	rows, err := uc.repo.GetByUUIDs(uuids)
	if err != nil {
		return nil, err
	}
	return uc.rowsToOutput(rows)
}

func (uc *PeriodicMeetingIgnore) Create(createdByUserID uint, input CreateIgnoreSettingInput) (ret0 *IgnoreSettingOutput, err error) {
	const op = "periodic_meeting_ignore_usecase.Create"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("operator_user_id", uint64(createdByUserID)),
	)
	defer func() {
		done(err)
	}()
	row, err := buildEntity(createdByUserID, input)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.Create(row); err != nil {
		return nil, err
	}
	outs, err := uc.rowsToOutput([]entity.PeriodicaryCreateMeetingIgnoreSetting{*row})
	if err != nil || len(outs) == 0 {
		return nil, err
	}
	return &outs[0], nil
}

func (uc *PeriodicMeetingIgnore) Creates(createdByUserID uint, inputs []CreateIgnoreSettingInput) (ret0 []IgnoreSettingOutput, err error) {
	const op = "periodic_meeting_ignore_usecase.Creates"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("operator_user_id", uint64(createdByUserID)),
	)
	defer func() {
		done(err)
	}()
	if len(inputs) == 0 {
		return []IgnoreSettingOutput{}, nil
	}
	rows := make([]entity.PeriodicaryCreateMeetingIgnoreSetting, len(inputs))
	for idx := range inputs {
		row, err := buildEntity(createdByUserID, inputs[idx])
		if err != nil {
			return nil, fmt.Errorf("定期面談作成除外設定の %d 件目%w", idx+1, err)
		}
		rows[idx] = *row
	}
	if err := uc.repo.Creates(rows); err != nil {
		return nil, err
	}
	return uc.rowsToOutput(rows)
}

func (uc *PeriodicMeetingIgnore) DeleteByUUID(settingUUID uuid.UUID) (err error) {
	const op = "periodic_meeting_ignore_usecase.DeleteByUUID"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.String("setting_uuid", settingUUID.String()),
	)
	defer func() {
		done(err)
	}()
	if _, err = uc.repo.GetByUUID(settingUUID); err != nil {
		return err
	}
	return uc.repo.DeleteByUUID(settingUUID)
}

func (uc *PeriodicMeetingIgnore) DeleteByUUIDs(uuids []uuid.UUID) (err error) {
	const op = "periodic_meeting_ignore_usecase.DeleteByUUIDs"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op)
	defer func() {
		done(err)
	}()
	if len(uuids) == 0 {
		return nil
	}
	unique := uniqueUUIDs(uuids)
	rows, err := uc.repo.GetByUUIDs(unique)
	if err != nil {
		return err
	}
	if len(rows) != len(unique) {
		return gorm.ErrRecordNotFound
	}
	return uc.repo.DeleteByUUIDs(unique)
}

func buildEntity(createdByUserID uint, input CreateIgnoreSettingInput) (*entity.PeriodicaryCreateMeetingIgnoreSetting, error) {
	if createdByUserID == 0 {
		return nil, ErrCreatedByUserIDInvalid
	}
	desc := strings.TrimSpace(input.Description)
	if desc == "" {
		return nil, ErrDescriptionEmpty
	}
	if input.IgnoredAtFrom.IsZero() {
		return nil, ErrIgnoredAtFromEmpty
	}
	if input.IgnoredAtTo.IsZero() {
		return nil, ErrIgnoredAtToEmpty
	}
	if input.IgnoredAtFrom.After(input.IgnoredAtTo) {
		return nil, ErrIgnoredAtRangeInvert
	}
	return &entity.PeriodicaryCreateMeetingIgnoreSetting{
		Description:   desc,
		IgnoredAtFrom: input.IgnoredAtFrom,
		IgnoredAtTo:   input.IgnoredAtTo,
		UserID:        createdByUserID,
	}, nil
}

func rowToOutput(row entity.PeriodicaryCreateMeetingIgnoreSetting, creator *entity.User) IgnoreSettingOutput {
	out := IgnoreSettingOutput{
		UUID:            row.UUID.String(),
		Description:     row.Description,
		IgnoredAtFrom:   row.IgnoredAtFrom,
		IgnoredAtTo:     row.IgnoredAtTo,
		CreatedByUserID: row.UserID,
		CreatedAt:       row.CreatedAt,
	}
	if creator != nil {
		out.CreatedByUserUUID = creator.UUID.String()
		out.CreatedByUserName = creator.Name
	}
	return out
}

func creatorUserIDs(rows []entity.PeriodicaryCreateMeetingIgnoreSetting) []uint {
	seen := make(map[uint]struct{}, len(rows))
	ids := make([]uint, 0, len(rows))
	for idx := range rows {
		id := rows[idx].UserID
		if id == 0 {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids
}

func (uc *PeriodicMeetingIgnore) rowsToOutput(rows []entity.PeriodicaryCreateMeetingIgnoreSetting) ([]IgnoreSettingOutput, error) {
	if len(rows) == 0 {
		return []IgnoreSettingOutput{}, nil
	}
	users, err := uc.userRepo.GetByIDs(creatorUserIDs(rows))
	if err != nil {
		return nil, fmt.Errorf("作成者の取得に失敗しました: %w", err)
	}
	byID := make(map[uint]*entity.User, len(users))
	for idx := range users {
		byID[users[idx].ID] = &users[idx]
	}
	out := make([]IgnoreSettingOutput, len(rows))
	for idx := range rows {
		out[idx] = rowToOutput(rows[idx], byID[rows[idx].UserID])
	}
	return out, nil
}

func uniqueUUIDs(uuids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(uuids))
	out := make([]uuid.UUID, 0, len(uuids))
	for idx := range uuids {
		if _, dup := seen[uuids[idx]]; dup {
			continue
		}
		seen[uuids[idx]] = struct{}{}
		out = append(out, uuids[idx])
	}
	return out
}

