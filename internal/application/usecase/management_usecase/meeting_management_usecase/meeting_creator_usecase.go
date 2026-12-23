package meeting_mng_usecase

import (
	"context"
	"fmt"
	"growlink/internal/application/converter"
	outputmodel "growlink/internal/application/model/output_model"
	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"
	logutils "growlink/internal/shared/logUtils"
	"growlink/internal/shared/utils"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

type MeetingCreator struct {
	meetingRepo  repository_interface.MeetingRepository
	pairingRepo  repository_interface.PairingRepository
	userRepo     repository_interface.UserRepository
	templateRepo repository_interface.TemplateRepository
}

func NewMeetingCreator(
	meetingRepo repository_interface.MeetingRepository,
	pairingRepo repository_interface.PairingRepository,
	userRepo repository_interface.UserRepository,
	templateRepo repository_interface.TemplateRepository,
) *MeetingCreator {
	return &MeetingCreator{
		meetingRepo:  meetingRepo,
		pairingRepo:  pairingRepo,
		userRepo:     userRepo,
		templateRepo: templateRepo,
	}
}

func calcScheduledAt(base time.Time) time.Time {
	normalized := utils.NormalizeScheduledAt(base)
	if utils.IsMonthOnlySchedule(normalized) {
		return utils.MonthStart(normalized)
	}
	nextImplementDay := normalized
	for utils.IsHoliday(nextImplementDay) {
		nextImplementDay = nextImplementDay.AddDate(0, 0, 1)
	}
	return nextImplementDay
}

func (uc *MeetingCreator) saveSharers(meetingID uint, sharerUserIDs []uint) error {
	if len(sharerUserIDs) == 0 {
		return nil
	}
	return uc.meetingRepo.ReplaceSharers(meetingID, sharerUserIDs)
}

func filterPairingsByIDs(pairings []entity.Pairing, pairingIDs []uint) []entity.Pairing {
	pairings = excludeTemporaryPairings(pairings)
	if len(pairingIDs) == 0 {
		return pairings
	}
	allowed := make(map[uint]bool, len(pairingIDs))
	for _, id := range pairingIDs {
		allowed[id] = true
	}
	filtered := make([]entity.Pairing, 0, len(pairingIDs))
	for _, p := range pairings {
		if allowed[p.ID] {
			filtered = append(filtered, p)
		}
	}
	return filtered
}

func excludeTemporaryPairings(pairings []entity.Pairing) []entity.Pairing {
	out := make([]entity.Pairing, len(pairings))
	for idx, p := range pairings {
		if !p.IsTemporary {
			out[idx] = p
		}
	}
	return out
}

func (uc *MeetingCreator) CreatePlannedMeetings(mentorID, templateID uint, menteeIDs []uint, scheduledAtDate time.Time, createdByUserID uint, sharerUserIDs []uint) (ret0 []outputmodel.MeetingOutput, err error) {
	const op = "meeting_mng_usecase.CreatePlannedMeetings"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("mentor_user_id", uint64(mentorID)),
		slog.Uint64("template_id", uint64(templateID)),
		slog.Any("mentee_user_ids", menteeIDs),
		slog.Time("scheduled_at_date", scheduledAtDate),
		slog.Uint64("operator_user_id", uint64(createdByUserID)),
		slog.Any("sharer_user_ids", sharerUserIDs),
	)
	defer func() {
		done(err)
	}()
	if mentorID == 0 {
		return nil, fmt.Errorf("メンターが指定されていません")
	}
	if len(menteeIDs) == 0 {
		return nil, fmt.Errorf("メンティが指定されていません")
	}
	result := make([]entity.Meeting, len(menteeIDs))
	for idx, menteeID := range menteeIDs {
		if menteeID == 0 {
			return nil, fmt.Errorf("無効なメンティが含まれています")
		}
		if menteeID == mentorID {
			return nil, fmt.Errorf("メンターと同じユーザをメンティに指定できません")
		}
		pair, err := uc.pairingRepo.CreateTemporaryPairing(menteeID, mentorID, createdByUserID)
		if err != nil {
			return nil, err
		}
		meeting, err := uc.meetingRepo.Create(&entity.Meeting{
			ScheduledAt:     calcScheduledAt(scheduledAtDate),
			Status:          valueobject.MeetingStatusPending,
			TemplateID:      templateID,
			PairingID:       pair.ID,
			CreatedByUserID: createdByUserID,
		})
		if err != nil {
			return nil, fmt.Errorf("ミーティングの作成に失敗しました: %w", err)
		}
		if err = uc.saveSharers(meeting.ID, sharerUserIDs); err != nil {
			return nil, err
		}
		result[idx] = *meeting
	}
	return converter.MeetingEntitiesToOutputs(result), nil
}

func (uc *MeetingCreator) CreateMeetingEveryMonth(mentorID, templateID uint, menteeIDs []uint, from, to time.Time, createdByUserID uint, sharerUserIDs []uint) (ret0 []outputmodel.MeetingOutput, err error) {
	const op = "meeting_mng_usecase.CreateMeetingEveryMonth"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("mentor_user_id", uint64(mentorID)),
		slog.Uint64("template_id", uint64(templateID)),
		slog.Any("mentee_user_ids", menteeIDs),
		slog.Time("from", from),
		slog.Time("to", to),
		slog.Uint64("operator_user_id", uint64(createdByUserID)),
		slog.Any("sharer_user_ids", sharerUserIDs),
	)
	defer func() {
		done(err)
	}()
	if mentorID == 0 {
		return nil, fmt.Errorf("メンターが指定されていません")
	}
	if len(menteeIDs) == 0 {
		return nil, fmt.Errorf("メンティが指定されていません")
	}
	implementDates := utils.ListSpecificMonth(from, to)
	if len(implementDates) == 0 {
		return converter.MeetingEntitiesToOutputs(nil), nil
	}
	pairingIDs := make([]uint, len(menteeIDs))
	for idx, menteeID := range menteeIDs {
		if menteeID == 0 {
			return nil, fmt.Errorf("無効なメンティが含まれています")
		}
		if menteeID == mentorID {
			return nil, fmt.Errorf("メンターと同じユーザをメンティに指定できません")
		}
		pair, err := uc.pairingRepo.CreateTemporaryPairing(menteeID, mentorID, createdByUserID)
		if err != nil {
			return nil, err
		}
		pairingIDs[idx] = pair.ID
	}
	group, gctx := errgroup.WithContext(context.Background())
	nPairings := len(pairingIDs)
	totalMeetings := len(implementDates) * nPairings
	result := make([]entity.Meeting, totalMeetings)
	for dateIdx, implementDate := range implementDates {
		group.Go(func() error {
			for pairIdx, pairingID := range pairingIDs {
				if err := gctx.Err(); err != nil {
					return fmt.Errorf("他ゴルーチンでエラーが発生したため処理を終了: %w", err)
				}
				meeting, err := uc.meetingRepo.Create(&entity.Meeting{
					ScheduledAt:     calcScheduledAt(implementDate),
					Status:          valueobject.MeetingStatusPending,
					TemplateID:      templateID,
					PairingID:       pairingID,
					CreatedByUserID: createdByUserID,
				})
				if err != nil {
					return fmt.Errorf("定期ミーティングのペアリングのミーティング作成に失敗しました: %w", err)
				}
				if err = uc.saveSharers(meeting.ID, sharerUserIDs); err != nil {
					return fmt.Errorf("共有者情報の保存に失敗しました: %w", err)
				}
				result[dateIdx*nPairings+pairIdx] = *meeting
			}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	return converter.MeetingEntitiesToOutputs(result), nil
}

func (uc *MeetingCreator) CreateMeetingEveryMonthWeekday(mentorID, templateID uint, menteeIDs []uint, from, to time.Time, week int, weekday time.Weekday, createdByUserID uint, sharerUserIDs []uint) (ret0 []outputmodel.MeetingOutput, err error) {
	const op = "meeting_mng_usecase.CreateMeetingEveryMonthWeekday"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("mentor_user_id", uint64(mentorID)),
		slog.Uint64("template_id", uint64(templateID)),
		slog.Any("mentee_user_ids", menteeIDs),
		slog.Time("from", from),
		slog.Time("to", to),
		slog.Int("week", week),
		slog.Int("weekday", int(weekday)),
		slog.Uint64("operator_user_id", uint64(createdByUserID)),
		slog.Any("sharer_user_ids", sharerUserIDs),
	)
	defer func() {
		done(err)
	}()
	if mentorID == 0 {
		return nil, fmt.Errorf("メンターが指定されていません")
	}
	if len(menteeIDs) == 0 {
		return nil, fmt.Errorf("メンティが指定されていません")
	}
	implementDates := utils.ListSpecificWeekdays(from, to, week, weekday)
	if len(implementDates) == 0 {
		return converter.MeetingEntitiesToOutputs(nil), nil
	}
	pairingIDs := make([]uint, len(menteeIDs))
	for idx, menteeID := range menteeIDs {
		if menteeID == 0 {
			return nil, fmt.Errorf("無効なメンティが含まれています")
		}
		if menteeID == mentorID {
			return nil, fmt.Errorf("メンターと同じユーザをメンティに指定できません")
		}
		pair, err := uc.pairingRepo.CreateTemporaryPairing(menteeID, mentorID, createdByUserID)
		if err != nil {
			return nil, err
		}
		pairingIDs[idx] = pair.ID
	}
	group, gctx := errgroup.WithContext(context.Background())
	nPairings := len(pairingIDs)
	totalMeetings := len(implementDates) * nPairings
	result := make([]entity.Meeting, totalMeetings)
	for dateIdx, implementDate := range implementDates {
		group.Go(func() error {
			for pairIdx, pairingID := range pairingIDs {
				if err := gctx.Err(); err != nil {
					return fmt.Errorf("他ゴルーチンでエラーが発生したため処理を終了: %w", err)
				}
				meeting, err := uc.meetingRepo.Create(&entity.Meeting{
					ScheduledAt:     calcScheduledAt(implementDate),
					Status:          valueobject.MeetingStatusPending,
					TemplateID:      templateID,
					PairingID:       pairingID,
					CreatedByUserID: createdByUserID,
				})
				if err != nil {
					return fmt.Errorf("定期ミーティングのペアリングのミーティング作成に失敗しました: %w", err)
				}
				if err = uc.saveSharers(meeting.ID, sharerUserIDs); err != nil {
					return fmt.Errorf("共有者情報の保存に失敗しました: %w", err)
				}
				result[dateIdx*nPairings+pairIdx] = *meeting
			}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	return converter.MeetingEntitiesToOutputs(result), nil
}

func (uc *MeetingCreator) CreateMeetingEveryMonthByPairings(templateID uint, from, to time.Time, createdByUserID uint, sharerUserIDs []uint, pairingIDs []uint) (ret0 []outputmodel.MeetingOutput, err error) {
	const op = "meeting_mng_usecase.CreateMeetingEveryMonthByPairings"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("template_id", uint64(templateID)),
		slog.Time("from", from),
		slog.Time("to", to),
		slog.Uint64("operator_user_id", uint64(createdByUserID)),
		slog.Any("sharer_user_ids", sharerUserIDs),
		slog.Any("pairing_ids", pairingIDs),
	)
	defer func() {
		done(err)
	}()
	if len(pairingIDs) == 0 {
		return nil, fmt.Errorf("ペアが指定されていません")
	}
	pairings, err := uc.pairingRepo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("ミーティング作成時に全てのペアリング情報の取得に失敗しました: %w", err)
	}
	pairings = filterPairingsByIDs(pairings, pairingIDs)
	if len(pairings) == 0 {
		return nil, fmt.Errorf("ペアがありません")
	}
	implementDates := utils.ListSpecificMonth(from, to)
	if len(implementDates) == 0 {
		return converter.MeetingEntitiesToOutputs(nil), nil
	}

	group, gctx := errgroup.WithContext(context.Background())
	nPairings := len(pairings)
	totalMeetings := len(implementDates) * nPairings
	result := make([]entity.Meeting, totalMeetings)
	for dateIdx, implementDate := range implementDates {
		group.Go(func() error {
			for pairIdx, pairing := range pairings {
				if err := gctx.Err(); err != nil {
					return fmt.Errorf("他ゴルーチンでエラーが発生したため処理を終了: %w", err)
				}

				meeting, err := uc.meetingRepo.Create(&entity.Meeting{
					ScheduledAt:     calcScheduledAt(implementDate),
					Status:          valueobject.MeetingStatusPending,
					TemplateID:      templateID,
					PairingID:       pairing.ID,
					CreatedByUserID: createdByUserID,
				})
				if err != nil {
					return fmt.Errorf("定期ミーティングのペアリングのミーティング作成に失敗しました: %w", err)
				}
				if err = uc.saveSharers(meeting.ID, sharerUserIDs); err != nil {
					return fmt.Errorf("共有者情報の保存に失敗しました: %w", err)
				}
				result[dateIdx*nPairings+pairIdx] = *meeting
			}
			return nil
		})
	}

	if err := group.Wait(); err != nil {
		return nil, fmt.Errorf("ペア指定での複数面談の作成に失敗しました: %w", err)
	}

	return converter.MeetingEntitiesToOutputs(result), nil
}

func (uc *MeetingCreator) CreateMeetingEveryMonthWeedayByPairings(templateID uint, from, to time.Time, week int, weekday time.Weekday, createdByUserID uint, sharerUserIDs []uint, pairingIDs []uint) (ret0 []outputmodel.MeetingOutput, err error) {
	const op = "meeting_mng_usecase.CreateMeetingEveryMonthWeedayByPairings"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("template_id", uint64(templateID)),
		slog.Time("from", from),
		slog.Time("to", to),
		slog.Int("week", week),
		slog.Int("weekday", int(weekday)),
		slog.Uint64("operator_user_id", uint64(createdByUserID)),
		slog.Any("sharer_user_ids", sharerUserIDs),
		slog.Any("pairing_ids", pairingIDs),
	)
	defer func() {
		done(err)
	}()
	if len(pairingIDs) == 0 {
		return nil, fmt.Errorf("ペアが指定されていません")
	}
	pairings, err := uc.pairingRepo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("ミーティング作成時に全てのペアリング情報の取得に失敗しました: %w", err)
	}
	pairings = filterPairingsByIDs(pairings, pairingIDs)
	if len(pairings) == 0 {
		return nil, fmt.Errorf("ペアがありません")
	}
	implementDates := utils.ListSpecificWeekdays(from, to, week, weekday)
	if len(implementDates) == 0 {
		return converter.MeetingEntitiesToOutputs(nil), nil
	}
	group, gctx := errgroup.WithContext(context.Background())
	nPairings := len(pairings)
	totalMeetings := len(implementDates) * nPairings
	result := make([]entity.Meeting, totalMeetings)
	for dateIdx, implementDate := range implementDates {
		group.Go(func() error {
			for pairIdx, pairing := range pairings {
				if err := gctx.Err(); err != nil {
					return fmt.Errorf("他ゴルーチンでエラーが発生したため処理を終了: %w", err)
				}
				meeting, err := uc.meetingRepo.Create(&entity.Meeting{
					ScheduledAt:     calcScheduledAt(implementDate),
					Status:          valueobject.MeetingStatusPending,
					TemplateID:      templateID,
					PairingID:       pairing.ID,
					CreatedByUserID: createdByUserID,
				})
				if err != nil {
					return fmt.Errorf("定期ミーティングのペアリングのミーティング作成に失敗しました: %w", err)
				}
				if err = uc.saveSharers(meeting.ID, sharerUserIDs); err != nil {
					return fmt.Errorf("共有者情報の保存に失敗しました: %w", err)
				}
				result[dateIdx*nPairings+pairIdx] = *meeting
			}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, fmt.Errorf("ペア指定での複数面談の作成に失敗しました: %w", err)
	}
	return converter.MeetingEntitiesToOutputs(result), nil
}

func (uc *MeetingCreator) CreateMeeting(pairingID, templateID uint, scheduledAtDate time.Time, createdByUserID uint, sharerUserIDs []uint) (ret0 *outputmodel.MeetingOutput, err error) {
	const op = "meeting_mng_usecase.CreateMeeting"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("pairing_id", uint64(pairingID)),
		slog.Uint64("template_id", uint64(templateID)),
		slog.Time("scheduled_at_date", scheduledAtDate),
		slog.Uint64("operator_user_id", uint64(createdByUserID)),
		slog.Any("sharer_user_ids", sharerUserIDs),
	)
	defer func() {
		done(err)
	}()
	meeting, err := uc.meetingRepo.Create(&entity.Meeting{
		Status:          valueobject.MeetingStatusPending,
		ScheduledAt:     calcScheduledAt(scheduledAtDate),
		TemplateID:      templateID,
		PairingID:       pairingID,
		CreatedByUserID: createdByUserID,
	})
	if err != nil {
		return nil, fmt.Errorf("ミーティングの作成に失敗しました: %w", err)
	}
	if err = uc.saveSharers(meeting.ID, sharerUserIDs); err != nil {
		return nil, err
	}
	return converter.MeetingEntityToOutputPtr(meeting), nil
}

func (uc *MeetingCreator) CreateMeetingByAll(templateID uint, scheduledAtDate time.Time, createdByUserID uint, sharerUserIDs []uint, pairingIDs []uint) (ret0 []outputmodel.MeetingOutput, err error) {
	const op = "meeting_mng_usecase.CreateMeetingByAll"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("template_id", uint64(templateID)),
		slog.Time("scheduled_at_date", scheduledAtDate),
		slog.Uint64("operator_user_id", uint64(createdByUserID)),
		slog.Any("sharer_user_ids", sharerUserIDs),
		slog.Any("pairing_ids", pairingIDs),
	)
	defer func() {
		done(err)
	}()
	pairings, err := uc.pairingRepo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("ミーティング作成時に全てのペアリング情報の取得に失敗しました: %w", err)
	}
	pairings = filterPairingsByIDs(pairings, pairingIDs)
	var (
		result = []entity.Meeting{}
		mux    = sync.Mutex{}
		wg     = sync.WaitGroup{}
	)
	errCh := make(chan error, len(pairings))
	for _, pairing := range pairings {
		wg.Add(1)
		pairing := pairing
		go func(pairingID uint, ec chan<- error) {
			defer wg.Done()
			meeting, err := uc.meetingRepo.Create(&entity.Meeting{
				ScheduledAt:     calcScheduledAt(scheduledAtDate),
				Status:          valueobject.MeetingStatusPending,
				TemplateID:      templateID,
				PairingID:       pairingID,
				CreatedByUserID: createdByUserID,
			})
			if err != nil {
				ec <- fmt.Errorf("全ペアリングのミーティング作成に失敗しました: %w", err)
				return
			}
			if err = uc.saveSharers(meeting.ID, sharerUserIDs); err != nil {
				ec <- err
				return
			}
			mux.Lock()
			result = append(result, *meeting)
			mux.Unlock()
		}(pairing.ID, errCh)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return nil, err
		}
	}
	return converter.MeetingEntitiesToOutputs(result), nil
}
