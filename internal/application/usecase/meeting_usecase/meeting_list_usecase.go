package meeting_usecase

import (
	"context"
	"fmt"
	"log/slog"

	"growlink/internal/application/converter"
	outputmodel "growlink/internal/application/model/output_model"
	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	logutils "growlink/internal/shared/logUtils"
)

type MeetingListUsecase struct {
	meetingRepo repository_interface.MeetingRepository
	pairingRepo repository_interface.PairingRepository
}

func NewMeetingListUsecase(
	meetingRepo repository_interface.MeetingRepository,
	pairingRepo repository_interface.PairingRepository,
) *MeetingListUsecase {
	return &MeetingListUsecase{
		meetingRepo: meetingRepo,
		pairingRepo: pairingRepo,
	}
}

func dedupeMeetings(meetings []outputmodel.MeetingOutput) []outputmodel.MeetingOutput {
	if len(meetings) == 0 {
		return meetings
	}
	seen := make(map[uint]struct{}, len(meetings))
	out := make([]outputmodel.MeetingOutput, 0, len(meetings))
	for _, m := range meetings {
		if _, ok := seen[m.ID]; ok {
			continue
		}
		seen[m.ID] = struct{}{}
		out = append(out, m)
	}
	return out
}

func (uc *MeetingListUsecase) ListMyMeeting(userID uint) (ret0 []outputmodel.MeetingOutput, err error) {
	const op = "meeting_usecase.ListMyMeeting"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
	)
	defer func() {
		done(err)
	}()
	pairings, err := uc.pairingRepo.GetByMenteeID(userID)
	if err != nil {
		return []outputmodel.MeetingOutput{}, nil
	}
	all := []outputmodel.MeetingOutput{}
	for _, pairing := range pairings {
		meetings, err := uc.meetingRepo.GetByPairingID(pairing.ID)
		if err != nil {
			return nil, fmt.Errorf("ミーティング一覧の取得に失敗しました: %w", err)
		}
		all = append(all, converter.MeetingEntitiesToOutputs(meetings)...)
	}
	return dedupeMeetings(all), nil
}

func (uc *MeetingListUsecase) pairingsForInvolvedTarget(userID uint, target string) ([]entity.Pairing, error) {
	switch target {
	case "mentor":
		pairings, err := uc.pairingRepo.GetByMentorIDContainsTemporaryPair(userID)
		if err != nil {
			return nil, fmt.Errorf("メンターID指定でのペアリング一覧の取得に失敗しました: %w", err)
		}
		return pairings, nil
	case "mentee":
		pairings, err := uc.pairingRepo.GetByMenteeIDContainsTemporaryPair(userID)
		if err != nil {
			return nil, fmt.Errorf("メンティーID指定でのペアリング一覧の取得に失敗しました: %w", err)
		}
		return pairings, nil
	default:
		pairingsByMenteeID, err := uc.pairingRepo.GetByMenteeIDContainsTemporaryPair(userID)
		if err != nil {
			return nil, fmt.Errorf("メンティーID指定でのペアリング一覧の取得に失敗しました: %w", err)
		}
		pairingsByMentorID, err := uc.pairingRepo.GetByMentorIDContainsTemporaryPair(userID)
		if err != nil {
			return nil, fmt.Errorf("メンターID指定でのペアリング一覧の取得に失敗しました: %w", err)
		}
		pairings := make([]entity.Pairing, len(pairingsByMenteeID)+len(pairingsByMentorID))
		copy(pairings, pairingsByMenteeID)
		copy(pairings[len(pairingsByMenteeID):], pairingsByMentorID)
		return pairings, nil
	}
}

func (uc *MeetingListUsecase) ListInvolvedMeetings(userID uint, target string) (ret0 []outputmodel.MeetingOutput, err error) {
	const op = "meeting_usecase.ListInvolvedMeetings"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
		slog.String("target", target),
	)
	defer func() {
		done(err)
	}()

	pairings, err := uc.pairingsForInvolvedTarget(userID, target)
	if err != nil {
		return nil, err
	}
	if len(pairings) == 0 {
		return []outputmodel.MeetingOutput{}, nil
	}

	pairingIDs := make([]uint, len(pairings))
	for idx, pairing := range pairings {
		pairingIDs[idx] = pairing.ID
	}

	meetings, err := uc.meetingRepo.GetByPairingIDs(pairingIDs)
	if err != nil {
		return nil, fmt.Errorf("ペアリングID指定での面談情報取得に失敗しました: %w", err)
	}
	// TODO; ソート順の考慮, 実施日 > 自分がメンティ > メンター氏名 > 自分がメンター > メンティ指名
	// slices.SortFunc(meetings, func(m1, m2 entity.Meeting) int {
	// })

	all := converter.MeetingEntitiesToOutputs(meetings)
	return dedupeMeetings(all), nil
}

func (uc *MeetingListUsecase) ListSharedMeetings(userID uint) (ret0 []outputmodel.MeetingOutput, err error) {
	const op = "meeting_usecase.ListSharedMeetings"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
	)
	defer func() {
		done(err)
	}()
	involved, err := uc.ListInvolvedMeetings(userID, "all")
	if err != nil {
		return nil, err
	}
	exclude := make(map[uint]struct{}, len(involved))
	for _, m := range involved {
		exclude[m.ID] = struct{}{}
	}

	meetingIDs, err := uc.meetingRepo.GetMeetingIDsBySharerUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("共有ミーティングの取得に失敗しました: %w", err)
	}
	meetings, err := uc.meetingRepo.GetByIDs(meetingIDs)
	if err != nil {
		return nil, fmt.Errorf("ミーティングの検索に失敗しました: %w", err)
	}
	shared := make([]outputmodel.MeetingOutput, len(meetings))
	for idx, meeting := range meetings {
		shared[idx] = converter.MeetingEntityToOutput(meeting)
	}

	filtered := make([]outputmodel.MeetingOutput, 0, len(shared))
	for _, m := range shared {
		if _, skip := exclude[m.ID]; skip {
			continue
		}
		filtered = append(filtered, m)
	}
	return dedupeMeetings(filtered), nil
}
