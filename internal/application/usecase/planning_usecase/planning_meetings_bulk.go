package planning_usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	meeting_usecase "growlink/internal/application/usecase/meeting_usecase"
	"growlink/internal/domain/entity"
	"growlink/internal/domain/valueobject"
	logutils "growlink/internal/shared/logUtils"

	"github.com/google/uuid"
)

var (
	ErrMeetingBulkEmpty         = errors.New("meeting uuids required")
	ErrMeetingBulkNotFound      = errors.New("meeting not found")
	ErrMeetingBulkForbidden     = errors.New("forbidden")
	ErrMeetingBulkInvalidStatus = errors.New("invalid status for bulk operation")
)

func (uc *PlanningAccessUsecase) BulkChangeTemplate(
	userID uint,
	authority valueobject.Authority,
	systemRole valueobject.SystemRole,
	meetingUUIDs []uuid.UUID,
	templateID uint,
) (err error) {
	const op = "planning_usecase.BulkChangeTemplate"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
		slog.Int("authority", int(authority)),
		slog.Int("system_role", int(systemRole)),
		slog.Any("meeting_uuids", meetingUUIDs),
		slog.Uint64("template_id", uint64(templateID)),
	)
	defer func() {
		done(err)
	}()
	meetings, err := uc.loadMeetingsForBulk(userID, authority, systemRole, meetingUUIDs)
	if err != nil {
		return err
	}
	if err := assertMeetingsStatus(meetings, valueobject.MeetingStatusPending); err != nil {
		return err
	}
	ids := meetingIDsFromEntities(meetings)
	return uc.meetingRepo.UpdateTemplates(ids, templateID)
}

func (uc *PlanningAccessUsecase) BulkReplaceSharers(
	userID uint,
	authority valueobject.Authority,
	systemRole valueobject.SystemRole,
	meetingUUIDs []uuid.UUID,
	sharerUserIDs []uint,
) (err error) {
	const op = "planning_usecase.BulkReplaceSharers"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
		slog.Int("authority", int(authority)),
		slog.Int("system_role", int(systemRole)),
		slog.Any("meeting_uuids", meetingUUIDs),
		slog.Any("sharer_user_ids", sharerUserIDs),
	)
	defer func() {
		done(err)
	}()
	meetings, err := uc.loadMeetingsForBulk(userID, authority, systemRole, meetingUUIDs)
	if err != nil {
		return err
	}
	if err := assertMeetingsSharerEditable(meetings, userID, systemRole); err != nil {
		return err
	}
	ids := meetingIDsFromEntities(meetings)
	return uc.meetingRepo.ReplaceSharersBulk(ids, sharerUserIDs)
}

func (uc *PlanningAccessUsecase) BulkChangeImplementDate(
	userID uint,
	authority valueobject.Authority,
	systemRole valueobject.SystemRole,
	meetingUUIDs []uuid.UUID,
	implementDate time.Time,
) (uuids []uuid.UUID, err error) {
	const op = "planning_usecase.BulkChangeImplementDate"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
		slog.Int("authority", int(authority)),
		slog.Int("system_role", int(systemRole)),
		slog.Any("meeting_uuids", meetingUUIDs),
		slog.Time("implement_date", implementDate),
	)
	defer func() {
		done(err)
	}()
	meetings, err := uc.loadMeetingsForBulk(userID, authority, systemRole, meetingUUIDs)
	if err != nil {
		return nil, err
	}
	if err := assertMeetingsNotDone(meetings); err != nil {
		return nil, err
	}
	if err := assertMeetingsImplementDateEditable(meetings, userID, systemRole); err != nil {
		return nil, err
	}
	ids := meetingIDsFromEntities(meetings)
	if err := uc.meetingRepo.UpdateImplementDates(ids, implementDate); err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, len(meetings))
	for idx := range meetings {
		out[idx] = meetings[idx].UUID
	}
	return out, nil
}

func (uc *PlanningAccessUsecase) BulkDeleteMeetings(
	userID uint,
	authority valueobject.Authority,
	systemRole valueobject.SystemRole,
	meetingUUIDs []uuid.UUID,
) (err error) {
	const op = "planning_usecase.BulkDeleteMeetings"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
		slog.Int("authority", int(authority)),
		slog.Int("system_role", int(systemRole)),
		slog.Any("meeting_uuids", meetingUUIDs),
	)
	defer func() {
		done(err)
	}()
	meetings, err := uc.loadMeetingsForBulk(userID, authority, systemRole, meetingUUIDs)
	if err != nil {
		return err
	}
	if err := assertMeetingsDeletable(meetings); err != nil {
		return err
	}
	ids := meetingIDsFromEntities(meetings)
	return uc.meetingRepo.Deletes(ids)
}

func (uc *PlanningAccessUsecase) loadMeetingsForBulk(
	userID uint,
	authority valueobject.Authority,
	systemRole valueobject.SystemRole,
	meetingUUIDs []uuid.UUID,
) ([]entity.Meeting, error) {
	if len(meetingUUIDs) == 0 {
		return nil, ErrMeetingBulkEmpty
	}
	meetings, err := uc.meetingRepo.GetByUUIDs(meetingUUIDs)
	if err != nil {
		return nil, err
	}
	if len(meetings) != len(meetingUUIDs) {
		return nil, ErrMeetingBulkNotFound
	}
	for idx := range meetings {
		if meetings[idx].DeletedAt.Valid {
			return nil, ErrMeetingBulkNotFound
		}
	}
	allowed, err := uc.planningMeetingIDAllowSet(userID, authority, systemRole)
	if err != nil {
		return nil, err
	}
	if allowed != nil {
		for idx := range meetings {
			if _, ok := allowed[meetings[idx].ID]; !ok {
				return nil, ErrMeetingBulkForbidden
			}
		}
	}
	return meetings, nil
}

func (uc *PlanningAccessUsecase) planningMeetingIDAllowSet(
	userID uint,
	authority valueobject.Authority,
	systemRole valueobject.SystemRole,
) (map[uint]struct{}, error) {
	if fullPlanningAccess(systemRole) || authority.IsOwner() {
		return nil, nil
	}
	list, err := uc.ListPlanningMeetings(userID, authority, systemRole)
	if err != nil {
		return nil, fmt.Errorf("面談一覧の取得に失敗しました: %w", err)
	}
	set := make(map[uint]struct{}, len(list))
	for _, m := range list {
		set[m.ID] = struct{}{}
	}
	return set, nil
}

func meetingIDsFromEntities(meetings []entity.Meeting) []uint {
	ids := make([]uint, len(meetings))
	for idx := range meetings {
		ids[idx] = meetings[idx].ID
	}
	return ids
}

func assertMeetingsStatus(meetings []entity.Meeting, want valueobject.MeetingStatus) error {
	for idx := range meetings {
		if meetings[idx].Status != want {
			return ErrMeetingBulkInvalidStatus
		}
	}
	return nil
}

func assertMeetingsDeletable(meetings []entity.Meeting) error {
	for idx := range meetings {
		switch meetings[idx].Status {
		case valueobject.MeetingStatusPending, valueobject.MeetingStatusDraft:
			continue
		default:
			return ErrMeetingBulkInvalidStatus
		}
	}
	return nil
}

func assertMeetingsNotDone(meetings []entity.Meeting) error {
	for idx := range meetings {
		if meetings[idx].Status == valueobject.MeetingStatusDone {
			return ErrMeetingBulkInvalidStatus
		}
	}
	return nil
}

func assertMeetingsSharerEditable(meetings []entity.Meeting, viewerID uint, systemRole valueobject.SystemRole) error {
	for idx := range meetings {
		if !meeting_usecase.CanEditMeetingSharers(&meetings[idx], viewerID, systemRole) {
			return ErrMeetingBulkForbidden
		}
	}
	return nil
}

func assertMeetingsImplementDateEditable(meetings []entity.Meeting, viewerID uint, systemRole valueobject.SystemRole) error {
	for idx := range meetings {
		if !meeting_usecase.CanEditMeetingImplementedDate(&meetings[idx], viewerID, systemRole) {
			return ErrMeetingBulkForbidden
		}
	}
	return nil
}

func (uc *PlanningAccessUsecase) ResolveSharerUserIDs(sharerUUIDs []string) ([]uint, error) {
	if len(sharerUUIDs) == 0 {
		return nil, nil
	}
	users, err := uc.userRepo.GetByUUIDs(sharerUUIDs)
	if err != nil {
		return nil, err
	}
	if len(users) != len(sharerUUIDs) {
		return nil, fmt.Errorf("invalid sharer uuids")
	}
	ids := make([]uint, len(users))
	for idx := range users {
		ids[idx] = users[idx].ID
	}
	return ids, nil
}

func ParseMeetingUUIDStrings(raw []string) ([]uuid.UUID, error) {
	out := make([]uuid.UUID, len(raw))
	for idx, s := range raw {
		id, err := uuid.Parse(s)
		if err != nil {
			return nil, fmt.Errorf("invalid meeting uuid")
		}
		out[idx] = id
	}
	return out, nil
}
