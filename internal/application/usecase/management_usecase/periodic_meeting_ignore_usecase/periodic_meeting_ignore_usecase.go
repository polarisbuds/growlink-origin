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

var ErrDescriptionEmpty = errors.New("説明を入力してください")

type IgnoreSettingOutput struct {
	UUID        string    `json:"uuid"`
	Description string    `json:"description"`
	IgnoredAt   time.Time `json:"ignoredAt"`
}

type CreateIgnoreSettingInput struct {
	Description string    `json:"description"`
	IgnoredAt   time.Time `json:"ignoredAt"`
}

type PeriodicMeetingIgnore struct {
	repo repository_interface.PeriodicaryCreateMeetingIgnoreSettingRepository
}

func NewPeriodicMeetingIgnore(repo repository_interface.PeriodicaryCreateMeetingIgnoreSettingRepository) *PeriodicMeetingIgnore {
	return &PeriodicMeetingIgnore{repo: repo}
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
	return rowsToOutput(rows), nil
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
	out := rowToOutput(*row)
	return &out, nil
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
	return rowsToOutput(rows), nil
}

func (uc *PeriodicMeetingIgnore) Create(input CreateIgnoreSettingInput) (ret0 *IgnoreSettingOutput, err error) {
	const op = "periodic_meeting_ignore_usecase.Create"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op)
	defer func() {
		done(err)
	}()
	row, err := buildEntity(input)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.Create(row); err != nil {
		return nil, err
	}
	out := rowToOutput(*row)
	return &out, nil
}

func (uc *PeriodicMeetingIgnore) Creates(inputs []CreateIgnoreSettingInput) (ret0 []IgnoreSettingOutput, err error) {
	const op = "periodic_meeting_ignore_usecase.Creates"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op)
	defer func() {
		done(err)
	}()
	if len(inputs) == 0 {
		return []IgnoreSettingOutput{}, nil
	}
	rows := make([]entity.PeriodicaryCreateMeetingIgnoreSetting, len(inputs))
	for idx := range inputs {
		row, err := buildEntity(inputs[idx])
		if err != nil {
			return nil, fmt.Errorf("定期面談作成除外設定の %d 件目%w", idx+1, err)
		}
		rows[idx] = *row
	}
	if err := uc.repo.Creates(rows); err != nil {
		return nil, err
	}
	return rowsToOutput(rows), nil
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

func buildEntity(input CreateIgnoreSettingInput) (*entity.PeriodicaryCreateMeetingIgnoreSetting, error) {
	desc := strings.TrimSpace(input.Description)
	if desc == "" {
		return nil, ErrDescriptionEmpty
	}
	if input.IgnoredAt.IsZero() {
		return nil, fmt.Errorf("除外日時を指定してください")
	}
	return &entity.PeriodicaryCreateMeetingIgnoreSetting{
		Description: desc,
		IgnoredAt:   input.IgnoredAt,
	}, nil
}

func rowToOutput(row entity.PeriodicaryCreateMeetingIgnoreSetting) IgnoreSettingOutput {
	return IgnoreSettingOutput{
		UUID:        row.UUID.String(),
		Description: row.Description,
		IgnoredAt:   row.IgnoredAt,
	}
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

func rowsToOutput(rows []entity.PeriodicaryCreateMeetingIgnoreSetting) []IgnoreSettingOutput {
	out := make([]IgnoreSettingOutput, len(rows))
	for idx := range rows {
		out[idx] = rowToOutput(rows[idx])
	}
	return out
}