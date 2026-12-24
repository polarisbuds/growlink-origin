package lineworks_usecase

import (
	"context"
	"errors"
	"fmt"
	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"
	"growlink/internal/shared/auth"
	"growlink/internal/shared/config"
	logutils "growlink/internal/shared/logUtils"
	"growlink/internal/shared/utils"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"
)

// Sender は LINE WORKS のユーザー1人へテキストを送る。
type Sender interface {
	SendUserMessage(ctx context.Context, userID, text string) error
}

type LineWorksUsecase struct {
	base                        string
	client                      Sender
	lineWorksMessageSettingRepo repository_interface.LineWorksMessageSettingRepository
	meetingRepo                 repository_interface.MeetingRepository
	pairingRepo                 repository_interface.PairingRepository
}

func New(client Sender, lineWorksMessageSetting repository_interface.LineWorksMessageSettingRepository, meetingRepo repository_interface.MeetingRepository, pairingRepo repository_interface.PairingRepository) *LineWorksUsecase {
	return &LineWorksUsecase{
		base:                        os.Getenv("BASE"),
		client:                      client,
		lineWorksMessageSettingRepo: lineWorksMessageSetting,
		meetingRepo:                 meetingRepo,
		pairingRepo:                 pairingRepo,
	}
}

// SendMessage は lineworksIDs の各ユーザーへ同じ本文を送る。
// 空の ID は飛ばす。1人でも失敗したら、残りの送信のあとでそのエラーを返す。
func (uc *LineWorksUsecase) SendMessage(ctx context.Context, lineworksIDs []string, message string) (err error) {
	const op = "lineworks_usecase.SendMessage"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op)
	defer func() {
		done(err)
	}()
	message = strings.TrimSpace(message)
	if message == "" {
		return fmt.Errorf("message is empty")
	}
	var errs []error
	sent := 0
	for _, id := range lineworksIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if err = uc.client.SendUserMessage(ctx, id, message); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", id, err))
			continue
		}
		sent++
	}
	if sent == 0 && len(errs) == 0 {
		return fmt.Errorf("lineworksIDs is empty")
	}
	return errors.Join(errs...)
}

const (
	UPD_NAME          = "[upd_name]"
	UPD_MAIL          = "[upd_mail]"
	MENTEE_NAME       = "[mentee]"
	MENTOR_NAME       = "[mentor]"
	IMP_YEAR          = "[year]"
	IMP_MONTH         = "[month]"
	IMP_DAY           = "[day]"
	URL               = "[url]"
	AUTO_NOTIFY_START = "{#auto}"
	AUTO_NOTIFY_END   = "{/auto}"
)

const (
	MENTOR_BLOCK_START = "{#mentor}"
	MENTOR_BLOCK_END   = "{/mentor}"

	MENTEE_BLOCK_START = "{#mentee}"
	MENTEE_BLOCK_END   = "{/mentee}"
)

func cutOfControlSyntax(msg string, senderKind valueobject.LineWorksMessageSenderKind) (string, error) {
	if msg == "" {
		return "", nil
	}

	var targetBlockStart, targetBlockEnd string
	var replaceBlockStartPlaceholder, replaceBlockEndPlaceholder string
	switch senderKind {
	case valueobject.SenderIsMentee:
		// 送信者がメンティの場合、通知先はメンターのためメンティ向けのブロックを削除し、メンターのプレースホルダを削除
		targetBlockStart, targetBlockEnd = MENTEE_BLOCK_START, MENTEE_BLOCK_END
		replaceBlockStartPlaceholder, replaceBlockEndPlaceholder = MENTOR_BLOCK_START, MENTOR_BLOCK_END
	case valueobject.SenderIsMentor:
		// 送信者がメンターの場合、通知先はメンティのためメンター向けのブロックを削除し、メンターのプレースホルダを削除
		targetBlockStart, targetBlockEnd = MENTOR_BLOCK_START, MENTOR_BLOCK_END
		replaceBlockStartPlaceholder, replaceBlockEndPlaceholder = MENTEE_BLOCK_START, MENTEE_BLOCK_END
	case valueobject.SenderIsSystem:
		// 形式上システムのものを置いてあるが、呼び出し時に２回呼び出して対応するためエラーで落とす
		return "", fmt.Errorf("Syntaxの削除ではシステムの権限を呼び出せません")
	default:
		return "", fmt.Errorf("unexpected CreatorKind: %#v", senderKind)
	}

	result := msg
	if strings.Contains(msg, targetBlockStart) && strings.Contains(msg, targetBlockEnd) {
		var builder strings.Builder
		builder.Grow(len(msg))
		pos := 0
		for {
			idx := strings.Index(msg[pos:], targetBlockStart)
			if idx == -1 {
				builder.WriteString(msg[pos:])
				break
			}
			start := pos + idx
			builder.WriteString(msg[pos:start])
			searchFrom := start + len(targetBlockStart)
			endIdx := strings.Index(msg[searchFrom:], targetBlockEnd)
			if endIdx == -1 {
				builder.WriteString(msg[start:])
				break
			}

			// 終了タグまで削除。後ろが改行なら行末として飲み込み、文字があれば共通部分として残す
			pos = searchFrom + endIdx + len(targetBlockEnd)
			atLineStart := start == 0 || msg[start-1] == '\n'
			if atLineStart {
				if strings.HasPrefix(msg[pos:], "\r\n") {
					pos += 2
				} else if strings.HasPrefix(msg[pos:], "\n") {
					pos += 1
				}
			}
		}
		result = builder.String()
	}
	result = stripBlockTags(result, replaceBlockStartPlaceholder, replaceBlockEndPlaceholder)
	return result, nil
}

func stripBlockTags(msg, startTag, endTag string) string {
	msg = strings.ReplaceAll(msg, startTag+"\r\n", "")
	msg = strings.ReplaceAll(msg, startTag+"\n", "")
	msg = strings.ReplaceAll(msg, startTag, "")
	msg = strings.ReplaceAll(msg, "\r\n"+endTag, "")
	msg = strings.ReplaceAll(msg, "\n"+endTag, "")
	msg = strings.ReplaceAll(msg, endTag, "")
	return msg
}

func senderKindForMessageCut(claims *auth.CustomClaims, pairing *entity.Pairing, lineWorksIDs []string) (valueobject.LineWorksMessageSenderKind, bool) {
	if pairing == nil {
		return 0, false
	}
	if pairing.MenteeID == claims.UserID {
		return valueobject.SenderIsMentee, true
	}
	if pairing.MentorID == claims.UserID {
		return valueobject.SenderIsMentor, true
	}
	if len(lineWorksIDs) != 1 {
		return 0, false
	}
	recipientID := lineWorksIDs[0]
	if pairing.Mentor != nil && recipientID == pairing.Mentor.LineWorksID {
		return valueobject.SenderIsMentee, true
	}
	if pairing.Mentee != nil && recipientID == pairing.Mentee.LineWorksID {
		return valueobject.SenderIsMentor, true
	}
	return 0, false
}

func isPairingMember(claims *auth.CustomClaims, pairing *entity.Pairing) bool {
	if pairing == nil {
		return false
	}
	return pairing.MenteeID == claims.UserID || pairing.MentorID == claims.UserID
}

func messageHasRoleBlocks(msg string) bool {
	return strings.Contains(msg, MENTOR_BLOCK_START) || strings.Contains(msg, MENTEE_BLOCK_START)
}

func (uc *LineWorksUsecase) embededdingMessageTemplate(msg string, claims *auth.CustomClaims, meeting *entity.Meeting, pairing *entity.Pairing, isEmbeddedDirectLink bool) string {
	result := msg
	if strings.Contains(result, UPD_NAME) {
		result = strings.ReplaceAll(result, UPD_NAME, claims.Name)
	}
	if strings.Contains(result, UPD_MAIL) {
		result = strings.ReplaceAll(result, UPD_MAIL, claims.Email)
	}
	if strings.Contains(result, MENTEE_NAME) {
		result = strings.ReplaceAll(result, MENTEE_NAME, pairing.Mentee.Name)
	}
	if strings.Contains(result, MENTOR_NAME) {
		result = strings.ReplaceAll(result, MENTOR_NAME, pairing.Mentor.Name)
	}
	if meeting.ScheduledAt.IsZero() {
		if strings.Contains(result, IMP_YEAR) {
			result = strings.ReplaceAll(result, IMP_YEAR, "")
		}
		if strings.Contains(result, IMP_MONTH) {
			result = strings.ReplaceAll(result, IMP_MONTH, "")
		}
		if strings.Contains(result, IMP_DAY) {
			result = strings.ReplaceAll(result, IMP_DAY, "")
		}
	} else {
		scheduledAt := utils.NormalizeScheduledAt(meeting.ScheduledAt)
		if strings.Contains(result, IMP_YEAR) {
			result = strings.ReplaceAll(result, IMP_YEAR, scheduledAt.Format("2006"))
		}
		if strings.Contains(result, IMP_MONTH) {
			result = strings.ReplaceAll(result, IMP_MONTH, scheduledAt.Format("01"))
		}
		if strings.Contains(result, IMP_DAY) {
			day := scheduledAt.Format("02")
			if utils.IsMonthOnlySchedule(scheduledAt) {
				day = ""
			}
			result = strings.ReplaceAll(result, IMP_DAY, day)
		}
	}
	if strings.Contains(result, URL) {
		origin := strings.TrimRight(uc.base, "/") + config.GetBasePath()
		if isEmbeddedDirectLink {
			result = strings.ReplaceAll(result, URL, fmt.Sprintf("%s/meetings/%s ", origin, meeting.UUID.String()))
		} else {
			result = strings.ReplaceAll(result, URL, origin)
		}
	}
	return result
}

func systemClaims() *auth.CustomClaims {
	return &auth.CustomClaims{
		Name:  "システム",
		Email: "system",
	}
}

type lineWorksMessageRquireInfo struct {
	meeting *entity.Meeting
	pairing *entity.Pairing
}

func (uc *LineWorksUsecase) getRequireInfo(meetingUUID uuid.UUID) (result lineWorksMessageRquireInfo, err error) {
	meeting, err := uc.meetingRepo.GetByUUID(meetingUUID)
	if err != nil {
		return lineWorksMessageRquireInfo{}, fmt.Errorf("ミーティングの取得に失敗しました: %w", err)
	}

	pairing, err := uc.pairingRepo.Get(meeting.PairingID)
	if err != nil {
		return lineWorksMessageRquireInfo{}, fmt.Errorf("ペアリングの取得に失敗しました: %w", err)
	}
	if !pairing.IsActive() {
		slog.Warn("メンター・メンティーが削除済みのため送信対象外としました",
			slog.String("pairing_uuid", pairing.UUID.String()),
		)
		return lineWorksMessageRquireInfo{}, errors.New("pairing is deactive. might be deleted user for mentor or mentee.")
	}
	return lineWorksMessageRquireInfo{
		meeting: meeting,
		pairing: pairing,
	}, nil
}

func (uc *LineWorksUsecase) getRequireInfoByMeetingUUIDs(uuids []uuid.UUID) (result []lineWorksMessageRquireInfo, err error) {
	meetings, err := uc.meetingRepo.GetByUUIDs(uuids)
	if err != nil {
		return nil, fmt.Errorf("ミーティングの取得に失敗しました: %w", err)
	}
	pairingIDs := make([]uint, len(meetings))
	for idx, meeting := range meetings {
		pairingIDs[idx] = meeting.PairingID
	}
	pairings, err := uc.pairingRepo.GetByIDs(pairingIDs)
	if err != nil {
		return nil, fmt.Errorf("ペアリングの取得に失敗しました: %w", err)
	}
	pairingByID := make(map[uint]*entity.Pairing, len(pairings))
	for idx := range pairings {
		pairing := &pairings[idx]
		if !pairing.IsActive() {
			slog.Info("メンター・メンティーが削除済みのため送信対象外としました",
				slog.String("pairing_uuid", pairing.UUID.String()),
			)
			continue
		}
		pairingByID[pairing.ID] = pairing
	}

	res := make([]lineWorksMessageRquireInfo, 0, len(meetings))
	for idx := range meetings {
		meeting := &meetings[idx]
		pairing, ok := pairingByID[meeting.PairingID]
		if !ok {
			continue
		}
		res = append(res, lineWorksMessageRquireInfo{meeting: meeting, pairing: pairing})
	}
	return res, nil
}

func (uc *LineWorksUsecase) SendSubmitMsg(ctx context.Context, claims *auth.CustomClaims, meetingUUID uuid.UUID) (err error) {
	const op = "lineworks_usecase.SendSubmitMsg"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.String("operator_uuid", claims.UUID),
		slog.String("meeting_uuid", meetingUUID.String()),
	)
	defer func() {
		done(err)
	}()

	return uc.sendMentor(ctx, claims, meetingUUID, valueobject.LineWorksMessageKindSubmit, true)
}

func (uc *LineWorksUsecase) SendCancelSubmittedMsg(ctx context.Context, claims *auth.CustomClaims, meetingUUID uuid.UUID) (err error) {
	const op = "lineworks_usecase.SencCancelSubmittedMsg"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.String("operator_uuid", claims.UUID),
		slog.String("meeting_uuid", meetingUUID.String()),
	)
	defer func() {
		done(err)
	}()

	return uc.sendMentor(ctx, claims, meetingUUID, valueobject.LineWorksMessageKindCancelSubmitted, true)
}

func (uc *LineWorksUsecase) SendUnsubmittedMsg(ctx context.Context, claims *auth.CustomClaims, meetingUUID uuid.UUID) (err error) {
	const op = "lineworks_usecase.SendUnsubmittedMsg"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.String("operator_uuid", claims.UUID),
		slog.String("meeting_uuid", meetingUUID.String()),
	)
	defer func() {
		done(err)
	}()

	return uc.sendMentee(ctx, claims, meetingUUID, valueobject.LineWorksMessageKindUnsubmitted, true)
}

func (uc *LineWorksUsecase) SendUnsubmittedMsgBySystem(ctx context.Context, meetingUUID uuid.UUID) (err error) {
	const op = "lineworks_usecase.SendUnsubmittedMsgBySystem"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.String("meeting_uuid", meetingUUID.String()),
	)
	defer func() {
		done(err)
	}()
	return uc.SendUnsubmittedMsg(ctx, systemClaims(), meetingUUID)
}

func (uc *LineWorksUsecase) SendNotConductedMsg(ctx context.Context, claims *auth.CustomClaims, meetingUUID uuid.UUID) (err error) {
	const op = "lineworks_usecase.SendNotConductedMsg"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.String("operator_uuid", claims.UUID),
		slog.String("meeting_uuid", meetingUUID.String()),
	)
	defer func() {
		done(err)
	}()

	return uc.sendMentor(ctx, claims, meetingUUID, valueobject.LineWorksMessageKindNotConducted, true)
}

func (uc *LineWorksUsecase) SendNotConductedMsgBySystem(ctx context.Context, meetingUUID uuid.UUID) (err error) {
	const op = "lineworks_usecase.SendNotConductedMsgBySystem"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.String("meeting_uuid", meetingUUID.String()),
	)
	defer func() {
		done(err)
	}()

	return uc.SendNotConductedMsg(ctx, systemClaims(), meetingUUID)
}

func (uc *LineWorksUsecase) SendCreateMeetingMsg(ctx context.Context, claims *auth.CustomClaims, meetingUUID uuid.UUID) (err error) {
	const op = "lineworks_usecase.SendCreateMeetingMsg"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.String("operator_uuid", claims.UUID),
		slog.String("meeting_uuid", meetingUUID.String()),
	)
	defer func() {
		done(err)
	}()

	meeting, err := uc.meetingRepo.GetByUUID(meetingUUID)
	if err != nil {
		return fmt.Errorf("面談情報の取得に失敗しました: %w", err)
	}

	menteeUUID := meeting.Pairing.Mentee.UUID.String()
	mentorUUID := meeting.Pairing.Mentor.UUID.String()
	if menteeUUID == claims.UUID {
		// 面談の作成者がメンティであった場合は、メンターへのみ通知を送信する
		return uc.sendMentor(ctx, claims, meetingUUID, valueobject.LineWorksMessageKindCreateMeetingByManual, true)
	} else if mentorUUID == claims.UUID {
		// 面談の作成者がメンターであった場合は、メンティーへのみ通知を送信する
		return uc.sendMentee(ctx, claims, meetingUUID, valueobject.LineWorksMessageKindCreateMeetingByManual, true)
	} else {
		// それ以外の場合は、システムの自動作成の想定。どちらにも通知される必要がある。
		return uc.sendBoth(ctx, claims, meetingUUID, valueobject.LineWorksMessageKindCreateMeetingByManual, true)
	}
}

func (uc *LineWorksUsecase) SendCreateMeetingMsgs(ctx context.Context, claims *auth.CustomClaims, meetingUUIDs []uuid.UUID) (err error) {
	const op = "lineworks_usecase.SendCreateMeetingMsg"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.String("operator_uuid", claims.UUID),
		slog.Any("meeting_uuids", meetingUUIDs),
	)
	defer func() {
		done(err)
	}()

	if len(meetingUUIDs) == 0 {
		return nil
	}

	infos, err := uc.getRequireInfoByMeetingUUIDs(meetingUUIDs)
	if err != nil {
		return err
	}

	toMentor := make([]lineWorksMessageRquireInfo, 0, len(infos))
	toMentee := make([]lineWorksMessageRquireInfo, 0, len(infos))
	toBoth := make([]lineWorksMessageRquireInfo, 0, len(infos))
	kind := valueobject.LineWorksMessageKindCreateMeetingByManual
	for _, info := range infos {
		if info.pairing == nil || info.pairing.Mentee == nil || info.pairing.Mentor == nil {
			continue
		}
		menteeUUID := info.pairing.Mentee.UUID.String()
		mentorUUID := info.pairing.Mentor.UUID.String()
		if menteeUUID == claims.UUID {
			// 面談の作成者がメンティーであった場合は、メンターへのみ通知を送信する
			toMentor = append(toMentor, info)
		} else if mentorUUID == claims.UUID {
			// 面談の作成者がメンターであった場合は、メンティーへのみ通知を送信する
			toMentee = append(toMentee, info)
		} else {
			// それ以外の場合は、システムの自動作成の想定。どちらにも通知される必要がある。
			toBoth = append(toBoth, info)
		}
	}

	var sendErrs []error
	if sendErr := uc.sendMentors(ctx, claims, toMentor, kind, true); sendErr != nil {
		sendErrs = append(sendErrs, sendErr)
	}
	if sendErr := uc.sendMentees(ctx, claims, toMentee, kind, true); sendErr != nil {
		sendErrs = append(sendErrs, sendErr)
	}
	if sendErr := uc.sendBoths(ctx, claims, toBoth, kind, true); sendErr != nil {
		sendErrs = append(sendErrs, sendErr)
	}

	if waitErr := errors.Join(sendErrs...); waitErr != nil {
		logutils.Error(ctx, logutils.LayerRepository, op, "LINE WORKSへの通知処理に失敗しました",
			slog.String("err", waitErr.Error()),
			slog.String("operator_uuid", claims.UUID),
			slog.Any("meeting_uuids", meetingUUIDs),
		)
	}
	return nil
}

func (uc *LineWorksUsecase) SendCreateMeetingMsgsBySystem(ctx context.Context, meetingUUIDs []uuid.UUID) (err error) {
	const op = "lineworks_usecase.SendCreateMeetingMsgsBySystem"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.Any("meeting_uuids", meetingUUIDs),
	)
	defer func() {
		done(err)
	}()

	if len(meetingUUIDs) == 0 {
		return nil
	}

	infos, err := uc.getRequireInfoByMeetingUUIDs(meetingUUIDs)
	if err != nil {
		return err
	}

	claims := systemClaims()
	toBoth := make([]lineWorksMessageRquireInfo, 0, len(infos))
	kind := valueobject.LineWorksMessageKindCreateMeetingByAuto
	for _, info := range infos {
		if info.pairing == nil || info.pairing.Mentee == nil || info.pairing.Mentor == nil {
			continue
		}
		toBoth = append(toBoth, info)
	}

	var sendErrs []error
	if sendErr := uc.sendBoths(ctx, claims, toBoth, kind, true); sendErr != nil {
		sendErrs = append(sendErrs, sendErr)
	}

	if waitErr := errors.Join(sendErrs...); waitErr != nil {
		logutils.Error(ctx, logutils.LayerRepository, op, "LINE WORKSへの通知処理に失敗しました",
			slog.String("err", waitErr.Error()),
			slog.String("operator_uuid", claims.UUID),
			slog.Any("meeting_uuids", meetingUUIDs),
		)
	}
	return nil
}

func (uc *LineWorksUsecase) SendClearScheduledAtMsg(ctx context.Context, claims *auth.CustomClaims, meetingUUID uuid.UUID) (err error) {
	const op = "lineworks_usecase.SendClearScheduledAtMsg"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.String("operator_uuid", claims.UUID),
		slog.String("meeting_uuid", meetingUUID.String()),
	)
	defer func() {
		done(err)
	}()

	info, err := uc.getRequireInfo(meetingUUID)
	if err != nil {
		return err
	}
	pairing := info.pairing
	if pairing == nil || pairing.Mentee == nil || pairing.Mentor == nil {
		return nil
	}
	kind := valueobject.LineWorksMessageKindClearImplementDate
	menteeUUID := pairing.Mentee.UUID.String()
	mentorUUID := pairing.Mentor.UUID.String()
	if menteeUUID == claims.UUID {
		return uc.sendMentors(ctx, claims, []lineWorksMessageRquireInfo{info}, kind, true)
	}
	if mentorUUID == claims.UUID {
		return uc.sendMentees(ctx, claims, []lineWorksMessageRquireInfo{info}, kind, true)
	}
	return nil
}

func (uc *LineWorksUsecase) SendChangeScheduledAtMsg(ctx context.Context, claims *auth.CustomClaims, meetingUUID uuid.UUID) (err error) {
	const op = "lineworks_usecase.SendChangeScheduledAtMsg"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.String("operator_uuid", claims.UUID),
		slog.String("meeting_uuid", meetingUUID.String()),
	)
	defer func() {
		done(err)
	}()

	info, err := uc.getRequireInfo(meetingUUID)
	if err != nil {
		return err
	}
	pairing := info.pairing
	if pairing == nil || pairing.Mentee == nil || pairing.Mentor == nil {
		return nil
	}
	kind := valueobject.LineWorksMessageKindSetImplementDate
	menteeUUID := pairing.Mentee.UUID.String()
	if menteeUUID == claims.UUID {
		return uc.sendMentors(ctx, claims, []lineWorksMessageRquireInfo{info}, kind, true)
	}
	mentorUUID := pairing.Mentor.UUID.String()
	if mentorUUID == claims.UUID {
		return uc.sendMentees(ctx, claims, []lineWorksMessageRquireInfo{info}, kind, true)
	}
	return nil
}

func (uc *LineWorksUsecase) sendBoth(ctx context.Context, claims *auth.CustomClaims, meetingUUID uuid.UUID, kind valueobject.LineWorksMessageKind, isEmbeddedDirectLink bool) (err error) {
	info, err := uc.getRequireInfo(meetingUUID)
	if err != nil {
		return err
	}
	meeting, pairing := info.meeting, info.pairing
	if pairing == nil {
		slog.Warn("ペアリングの情報が存在しませんでした",
			slog.String("meetings.uuid", meetingUUID.String()),
			slog.String("operator_uuid", claims.UUID),
			slog.String("meeting_uuid", meetingUUID.String()),
		)
		return nil
	}

	sendUserLineWorksIDs := make([]string, 0, 2)
	if mentorLineWorksID := pairing.Mentor.LineWorksID; mentorLineWorksID != "" {
		sendUserLineWorksIDs = append(sendUserLineWorksIDs, mentorLineWorksID)
	}
	if menteeLineWorksID := pairing.Mentee.LineWorksID; menteeLineWorksID != "" {
		sendUserLineWorksIDs = append(sendUserLineWorksIDs, menteeLineWorksID)
	}
	if len(sendUserLineWorksIDs) == 0 {
		slog.Error("LINE WORKSのIDが設定されていません",
			slog.Any("uuids", sendUserLineWorksIDs),
			slog.String("operator_uuid", claims.UUID),
			slog.String("meeting_uuid", meetingUUID.String()),
			slog.String("pairing_uuid", pairing.UUID.String()),
		)
		return nil
	}

	if !isPairingMember(claims, pairing) {
		return uc.sendBoths(ctx, claims, []lineWorksMessageRquireInfo{info}, kind, isEmbeddedDirectLink)
	}

	sendUserLineWorksIDs = allowedLineWorksIDs(pairing, kind, claims.UUID, meetingUUID.String())
	if len(sendUserLineWorksIDs) == 0 {
		return nil
	}

	notifyMessage, err := uc.lineWorksMessageSettingRepo.GetLineWorksMessageByKind(ctx, kind)
	if err != nil {
		slog.Error(fmt.Sprintf("%s文の取得に失敗しました", kind.DefaultTitle()),
			slog.String("err", err.Error()),
			slog.String("operator_uuid", claims.UUID),
			slog.String("meeting_uuid", meetingUUID.String()),
			slog.String("pairing_uuid", pairing.UUID.String()),
		)
		return err
	}
	message := uc.embededdingMessageTemplate(notifyMessage.Content, claims, meeting, pairing, isEmbeddedDirectLink)
	if err := uc.SendMessage(ctx, sendUserLineWorksIDs, message); err != nil {
		slog.Error(fmt.Sprintf("%sに失敗しました", kind.DefaultTitle()),
			slog.String("err", err.Error()),
			slog.String("operator_uuid", claims.UUID),
			slog.String("meeting_uuid", meetingUUID.String()),
			slog.String("pairing_uuid", pairing.UUID.String()),
		)
		return err
	}
	return nil
}

func (uc *LineWorksUsecase) sendMentor(ctx context.Context, claims *auth.CustomClaims, meetingUUID uuid.UUID, kind valueobject.LineWorksMessageKind, isEmbeddedDirectLink bool) (err error) {
	info, err := uc.getRequireInfo(meetingUUID)
	if err != nil {
		return err
	}
	meeting, pairing := info.meeting, info.pairing
	if pairing == nil {
		slog.Error("ペアリングの情報が存在しません",
			slog.String("meetings.uuid", meetingUUID.String()),
			slog.String("operator_uuid", claims.UUID),
			slog.String("meeting_uuid", meetingUUID.String()),
		)
		return nil
	}
	if pairing.Mentor.LineWorksID == "" {
		slog.Error("メンターのLINE WORKSのIDが設定されていません",
			slog.String("mentor.uuid", pairing.Mentor.UUID.String()),
			slog.String("operator_uuid", claims.UUID),
			slog.String("meeting_uuid", meetingUUID.String()),
			slog.String("pairing_uuid", pairing.UUID.String()),
		)
		return nil
	}
	if skipDisabledLineWorksNotify(pairing.Mentor, kind, meetingUUID.String(), pairing.UUID.String(), claims.UUID) {
		return nil
	}

	notifyMessage, err := uc.lineWorksMessageSettingRepo.GetLineWorksMessageByKind(ctx, kind)
	if err != nil {
		slog.Error(fmt.Sprintf("%s文の取得に失敗しました", kind.DefaultTitle()),
			slog.String("err", err.Error()),
			slog.String("operator_uuid", claims.UUID),
			slog.String("meeting_uuid", meetingUUID.String()),
			slog.String("pairing_uuid", pairing.UUID.String()),
		)
		return err
	}
	message := uc.embededdingMessageTemplate(notifyMessage.Content, claims, meeting, pairing, isEmbeddedDirectLink)
	if err := uc.client.SendUserMessage(ctx, pairing.Mentor.LineWorksID, message); err != nil {
		slog.Error(fmt.Sprintf("%sに失敗しました", kind.DefaultTitle()),
			slog.String("err", err.Error()),
			slog.String("operator_uuid", claims.UUID),
			slog.String("meeting_uuid", meetingUUID.String()),
			slog.String("pairing_uuid", pairing.UUID.String()),
		)
		return err
	}
	return nil
}

func (uc *LineWorksUsecase) sendMentee(ctx context.Context, claims *auth.CustomClaims, meetingUUID uuid.UUID, kind valueobject.LineWorksMessageKind, isEmbeddedDirectLink bool) (err error) {
	info, err := uc.getRequireInfo(meetingUUID)
	if err != nil {
		return err
	}
	meeting, pairing := info.meeting, info.pairing
	if pairing == nil {
		slog.Error("ペアリングの情報が存在しません",
			slog.String("meetings.uuid", meetingUUID.String()),
			slog.String("operator_uuid", claims.UUID),
			slog.String("meeting_uuid", meetingUUID.String()),
		)
		return nil
	}
	if pairing.Mentee.LineWorksID == "" {
		slog.Error("メンティーのLINE WORKSのIDが設定されていません",
			slog.String("mentor.uuid", pairing.Mentor.UUID.String()),
			slog.String("operator_uuid", claims.UUID),
			slog.String("meeting_uuid", meetingUUID.String()),
			slog.String("pairing_uuid", pairing.UUID.String()),
		)
		return nil
	}
	if skipDisabledLineWorksNotify(pairing.Mentee, kind, meetingUUID.String(), pairing.UUID.String(), claims.UUID) {
		return nil
	}

	notifyMessage, err := uc.lineWorksMessageSettingRepo.GetLineWorksMessageByKind(ctx, kind)
	if err != nil {
		slog.Error(fmt.Sprintf("%s文の取得に失敗しました", kind.DefaultTitle()),
			slog.String("err", err.Error()),
			slog.String("operator_uuid", claims.UUID),
			slog.String("meeting_uuid", meetingUUID.String()),
			slog.String("pairing_uuid", pairing.UUID.String()),
		)
	}
	message := uc.embededdingMessageTemplate(notifyMessage.Content, claims, meeting, pairing, isEmbeddedDirectLink)
	if err := uc.client.SendUserMessage(ctx, pairing.Mentee.LineWorksID, message); err != nil {
		slog.Error(fmt.Sprintf("%sに失敗しました", kind.DefaultTitle()),
			slog.String("err", err.Error()),
			slog.String("operator_uuid", claims.UUID),
			slog.String("meeting_uuid", meetingUUID.String()),
			slog.String("pairing_uuid", pairing.UUID.String()),
		)
	}
	return nil
}

type lineWorksPreparedDelivery struct {
	info         lineWorksMessageRquireInfo
	lineWorksIDs []string
}

func (uc *LineWorksUsecase) sendPrepared(
	ctx context.Context,
	claims *auth.CustomClaims,
	deliveries []lineWorksPreparedDelivery,
	kind valueobject.LineWorksMessageKind,
	isEmbeddedDirectLink bool,
) error {
	if len(deliveries) == 0 {
		return nil
	}

	notifyMessage, err := uc.lineWorksMessageSettingRepo.GetLineWorksMessageByKind(ctx, kind)
	if err != nil {
		slog.Error(fmt.Sprintf("%s文の取得に失敗しました", kind.DefaultTitle()),
			slog.String("err", err.Error()),
			slog.String("operator_uuid", claims.UUID),
		)
		return err
	}

	sem := semaphore.NewWeighted(3)
	bg := context.WithoutCancel(ctx)
	group, gctx := errgroup.WithContext(bg)
	for idx := range deliveries {
		sem.Acquire(gctx, 1)
		group.Go(func() error {
			defer sem.Release(1)
			delivery := deliveries[idx]
			meeting := delivery.info.meeting
			pairing := delivery.info.pairing
			if meeting == nil || pairing == nil {
				return nil
			}
			if len(delivery.lineWorksIDs) == 0 {
				return nil
			}
			message := notifyMessage.Content
			if kind == valueobject.LineWorksMessageKindCreateMeetingByManual ||
				kind == valueobject.LineWorksMessageKindCreateMeetingByAuto ||
				kind == valueobject.LineWorksMessageKindSetImplementDate ||
				kind == valueobject.LineWorksMessageKindClearImplementDate {
				if messageHasRoleBlocks(message) {
					if senderKind, ok := senderKindForMessageCut(claims, pairing, delivery.lineWorksIDs); ok {
						var cutErr error
						message, cutErr = cutOfControlSyntax(message, senderKind)
						if cutErr != nil {
							return fmt.Errorf("メンター・メンティーブロックの置換に失敗しました: %w", cutErr)
						}
					}
				}
			}

			message = uc.embededdingMessageTemplate(message, claims, meeting, pairing, isEmbeddedDirectLink)
			var sendErr error
			if len(delivery.lineWorksIDs) == 1 {
				sendErr = uc.client.SendUserMessage(gctx, delivery.lineWorksIDs[0], message)
			} else {
				sendErr = uc.SendMessage(gctx, delivery.lineWorksIDs, message)
			}
			time.Sleep(time.Second)
			if sendErr != nil {
				slog.Error(fmt.Sprintf("%sに失敗しました", kind.DefaultTitle()),
					slog.String("meetings.uuid", meeting.UUID.String()),
					slog.String("meeting_uuid", meeting.UUID.String()),
					slog.String("pairing_uuid", pairing.UUID.String()),
					slog.String("operator_uuid", claims.UUID),
					slog.String("err", sendErr.Error()))
			}
			return sendErr
		})
	}
	return group.Wait()
}

func (uc *LineWorksUsecase) sendMentors(
	ctx context.Context,
	claims *auth.CustomClaims,
	infos []lineWorksMessageRquireInfo,
	kind valueobject.LineWorksMessageKind,
	isEmbeddedDirectLink bool) error {
	deliveries := make([]lineWorksPreparedDelivery, 0, len(infos))
	for idx := range infos {
		info := infos[idx]
		pairing := info.pairing
		meeting := info.meeting
		if meeting == nil || pairing == nil {
			slog.Error("ペアリングの情報が存在しません",
				slog.String("meetings.uuid", meetingUUIDStr(meeting)),
				slog.String("meeting_uuid", meetingUUIDStr(meeting)),
				slog.String("operator_uuid", claims.UUID),
			)
			continue
		}
		if pairing.Mentor == nil || pairing.Mentor.LineWorksID == "" {
			slog.Error("メンターのLINE WORKSのIDが設定されていません",
				slog.String("meetings.uuid", meeting.UUID.String()),
				slog.String("meeting_uuid", meeting.UUID.String()),
				slog.String("pairing_uuid", pairing.UUID.String()),
				slog.String("operator_uuid", claims.UUID),
			)
			continue
		}
		if pairing.Mentee == nil {
			slog.Warn("メンティの情報が取得できません",
				slog.String("meetings.uuid", meeting.UUID.String()),
				slog.String("meeting_uuid", meeting.UUID.String()),
				slog.String("pairing_uuid", pairing.UUID.String()),
				slog.String("operator_uuid", claims.UUID))
			continue
		} else if pairing.Mentee.LineWorksID == "" {
			slog.Warn("メンティのLINE WORKSのIDが設定されていません",
				slog.String("meetings.uuid", meeting.UUID.String()),
				slog.String("meeting_uuid", meeting.UUID.String()),
				slog.String("pairing_uuid", pairing.UUID.String()),
				slog.String("operator_uuid", claims.UUID),
			)
		}
		if skipDisabledLineWorksNotify(pairing.Mentor, kind, meeting.UUID.String(), pairing.UUID.String(), claims.UUID) {
			continue
		}
		deliveries = append(deliveries, lineWorksPreparedDelivery{
			info:         info,
			lineWorksIDs: []string{pairing.Mentor.LineWorksID},
		})
	}
	return uc.sendPrepared(ctx, claims, deliveries, kind, isEmbeddedDirectLink)
}

func (uc *LineWorksUsecase) sendMentees(
	ctx context.Context,
	claims *auth.CustomClaims,
	infos []lineWorksMessageRquireInfo,
	kind valueobject.LineWorksMessageKind,
	isEmbeddedDirectLink bool,
) error {
	deliveries := make([]lineWorksPreparedDelivery, 0, len(infos))
	for idx := range infos {
		info := infos[idx]
		pairing := info.pairing
		meeting := info.meeting
		if meeting == nil || pairing == nil {
			slog.Error("ペアリングの情報が存在しません",
				slog.String("meetings.uuid", meetingUUIDStr(meeting)),
				slog.String("meeting_uuid", meetingUUIDStr(meeting)),
				slog.String("operator_uuid", claims.UUID),
			)
			continue
		}

		if pairing.Mentor == nil {
			slog.Warn("メンターの情報が取得できません",
				slog.String("meetings.uuid", meeting.UUID.String()),
				slog.String("meeting_uuid", meeting.UUID.String()),
				slog.String("pairing_uuid", pairing.UUID.String()),
				slog.String("operator_uuid", claims.UUID))
			continue
		} else if pairing.Mentor.LineWorksID == "" {
			slog.Warn("メンターのLINE WORKSのIDが設定されていません",
				slog.String("meetings.uuid", meeting.UUID.String()),
				slog.String("meeting_uuid", meeting.UUID.String()),
				slog.String("pairing_uuid", pairing.UUID.String()),
				slog.String("operator_uuid", claims.UUID),
			)
		}

		if pairing.Mentee == nil || pairing.Mentee.LineWorksID == "" {
			slog.Error("メンティーのLINE WORKSのIDが設定されていません",
				slog.String("meetings.uuid", meeting.UUID.String()),
				slog.String("meeting_uuid", meeting.UUID.String()),
				slog.String("pairing_uuid", pairing.UUID.String()),
				slog.String("operator_uuid", claims.UUID),
			)
			continue
		}
		if skipDisabledLineWorksNotify(pairing.Mentee, kind, meeting.UUID.String(), pairing.UUID.String(), claims.UUID) {
			continue
		}
		deliveries = append(deliveries, lineWorksPreparedDelivery{
			info:         info,
			lineWorksIDs: []string{pairing.Mentee.LineWorksID},
		})
	}
	return uc.sendPrepared(ctx, claims, deliveries, kind, isEmbeddedDirectLink)
}

func (uc *LineWorksUsecase) sendBoths(
	ctx context.Context,
	claims *auth.CustomClaims,
	infos []lineWorksMessageRquireInfo,
	kind valueobject.LineWorksMessageKind,
	isEmbeddedDirectLink bool,
) error {
	deliveries := make([]lineWorksPreparedDelivery, 0, len(infos))
	for _, info := range infos {
		pairing := info.pairing
		meeting := info.meeting
		if meeting == nil || pairing == nil {
			slog.Warn("ペアリングの情報が存在しませんでした",
				slog.String("meetings.uuid", meetingUUIDStr(meeting)),
				slog.String("meeting_uuid", meetingUUIDStr(meeting)),
				slog.String("operator_uuid", claims.UUID),
			)
			continue
		}
		hasRecipient := false
		if id, ok := allowedLineWorksID(pairing.Mentor, kind, meeting.UUID.String(), pairing.UUID.String(), claims.UUID); ok {
			hasRecipient = true
			deliveries = append(deliveries, lineWorksPreparedDelivery{
				info:         info,
				lineWorksIDs: []string{id},
			})
		}
		if id, ok := allowedLineWorksID(pairing.Mentee, kind, meeting.UUID.String(), pairing.UUID.String(), claims.UUID); ok {
			hasRecipient = true
			deliveries = append(deliveries, lineWorksPreparedDelivery{
				info:         info,
				lineWorksIDs: []string{id},
			})
		}
		if !hasRecipient && lineWorksIDMissing(pairing.Mentor) && lineWorksIDMissing(pairing.Mentee) {
			slog.Error("LINE WORKSのIDが設定されていません",
				slog.String("meetings.uuid", meeting.UUID.String()),
				slog.String("meeting_uuid", meeting.UUID.String()),
				slog.String("pairing_uuid", pairing.UUID.String()),
				slog.String("operator_uuid", claims.UUID),
			)
			continue
		}
	}
	return uc.sendPrepared(ctx, claims, deliveries, kind, isEmbeddedDirectLink)
}

func meetingUUIDStr(meeting *entity.Meeting) string {
	if meeting == nil {
		return ""
	}
	return meeting.UUID.String()
}

func lineWorksIDMissing(user *entity.User) bool {
	return user == nil || user.LineWorksID == ""
}

func allowedLineWorksIDs(pairing *entity.Pairing, kind valueobject.LineWorksMessageKind, operatorUUID, meetingUUID string) []string {
	ids := make([]string, 0, 2)
	pairingUUID := ""
	if pairing != nil {
		pairingUUID = pairing.UUID.String()
	}
	if id, ok := allowedLineWorksID(pairing.Mentor, kind, meetingUUID, pairingUUID, operatorUUID); ok {
		ids = append(ids, id)
	}
	if id, ok := allowedLineWorksID(pairing.Mentee, kind, meetingUUID, pairingUUID, operatorUUID); ok {
		ids = append(ids, id)
	}
	return ids
}

func allowedLineWorksID(user *entity.User, kind valueobject.LineWorksMessageKind, meetingUUID, pairingUUID, operatorUUID string) (string, bool) {
	if lineWorksIDMissing(user) {
		return "", false
	}
	if skipDisabledLineWorksNotify(user, kind, meetingUUID, pairingUUID, operatorUUID) {
		return "", false
	}
	return user.LineWorksID, true
}

func skipDisabledLineWorksNotify(user *entity.User, kind valueobject.LineWorksMessageKind, meetingUUID, pairingUUID, operatorUUID string) bool {
	if user.AllowsLineWorksNotify(kind) {
		return false
	}
	slog.Info("通知設定がオフのため送信をスキップしました",
		slog.String("kind", kind.DefaultTitle()),
		slog.String("user_uuid", user.UUID.String()),
		slog.String("meeting_uuid", meetingUUID),
		slog.String("pairing_uuid", pairingUUID),
		slog.String("operator_uuid", operatorUUID),
	)
	return true
}

func (uc *LineWorksUsecase) SendOverdueMeetingReminders(ctx context.Context) (err error) {
	const op = "lineworks_usecase.SendOverdueMeetingReminders"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op)
	defer func() {
		done(err)
	}()

	pairings, err := uc.pairingRepo.GetAll()
	if err != nil {
		return fmt.Errorf("ペアリング一覧の取得に失敗しました: %w", err)
	}

	today := utils.GetStartOfDay(time.Now())
	var errs []error

	type overdueTarget struct {
		meetingUUID        uuid.UUID
		toMentee, toMentor bool
	}
	targets := make([]overdueTarget, 0)

	pairingIDs := make([]uint, len(pairings))
	for idx, pairing := range pairings {
		pairingIDs[idx] = pairing.ID
	}

	meetings, err := uc.meetingRepo.GetByPairingIDsByMonth(pairingIDs, today)
	if err != nil {
		return fmt.Errorf("面談の取得に失敗しました: %w", err)
	}

	for _, meeting := range meetings {
		if meeting.Status == valueobject.MeetingStatusDone {
			continue
		}
		if meeting.ImplementedAt != nil {
			continue
		}
		sched := meeting.ScheduledAt.In(today.Location())
		if sched.Year() != today.Year() || sched.Month() != today.Month() {
			continue
		}

		switch meeting.Status {
		case valueobject.MeetingStatusPending, valueobject.MeetingStatusDraft:
			targets = append(targets, overdueTarget{meetingUUID: meeting.UUID, toMentee: true, toMentor: true})
		case valueobject.MeetingStatusSubmitted:
			targets = append(targets, overdueTarget{meetingUUID: meeting.UUID, toMentor: true})
		default:
			continue
		}
	}

	if len(targets) == 0 {
		return nil
	}

	meetingUUIDs := make([]uuid.UUID, len(targets))
	for idx, target := range targets {
		meetingUUIDs[idx] = target.meetingUUID
	}
	infos, fetchErr := uc.getRequireInfoByMeetingUUIDs(meetingUUIDs)
	if fetchErr != nil {
		return fetchErr
	}
	infoByMeetingUUID := make(map[string]lineWorksMessageRquireInfo, len(infos))
	for idx := range infos {
		info := infos[idx]
		if info.meeting == nil {
			continue
		}
		infoByMeetingUUID[info.meeting.UUID.String()] = info
	}

	toMentee := make([]lineWorksMessageRquireInfo, 0, len(targets))
	toMentor := make([]lineWorksMessageRquireInfo, 0, len(targets))
	for _, target := range targets {
		info, ok := infoByMeetingUUID[target.meetingUUID.String()]
		if !ok {
			continue
		}
		if target.toMentee {
			toMentee = append(toMentee, info)
		}
		if target.toMentor {
			toMentor = append(toMentor, info)
		}
	}

	claims := systemClaims()
	if sendErr := uc.sendMentees(ctx, claims, toMentee, valueobject.LineWorksMessageKindUnsubmitted, true); sendErr != nil {
		slog.Error("未提出リマインド送信失敗",
			slog.String("err", sendErr.Error()),
			slog.String("operator_uuid", claims.UUID),
			slog.Any("meeting_uuids", meetingUUIDs),
		)
		errs = append(errs, sendErr)
	}
	if sendErr := uc.sendMentors(ctx, claims, toMentor, valueobject.LineWorksMessageKindNotConducted, true); sendErr != nil {
		slog.Error("未実施リマインド送信失敗",
			slog.String("err", sendErr.Error()),
			slog.String("operator_uuid", claims.UUID),
			slog.Any("meeting_uuids", meetingUUIDs),
		)
		errs = append(errs, sendErr)
	}

	return errors.Join(errs...)
}
