package lineworks_usecase

import (
	"fmt"
	"time"

	"growlink/internal/domain/entity"
	"growlink/internal/domain/valueobject"
	"growlink/internal/shared/auth"

	"github.com/google/uuid"
)

const (
	previewAudienceMentor = "mentor"
	previewAudienceMentee = "mentee"
	previewMentorLW       = "preview-mentor"
	previewMenteeLW       = "preview-mentee"
)

type LineWorksMessagePreviewInput struct {
	UUID     string `json:"uuid"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	Audience string `json:"audience"`
}

type LineWorksMessagePreviewResult struct {
	Text      string `json:"text"`
	CutFailed bool   `json:"cutFailed"`
}

func (uc *LineWorksUsecase) PreviewMessage(input LineWorksMessagePreviewInput) (LineWorksMessagePreviewResult, error) {
	uid, err := uuid.Parse(input.UUID)
	if err != nil {
		return LineWorksMessagePreviewResult{}, fmt.Errorf("uuidのパースに失敗しました: %w", err)
	}
	messageSetting, err := uc.lineWorksMessageSettingRepo.GetByUUID(uid)
	if err != nil {
		return LineWorksMessagePreviewResult{}, fmt.Errorf("LINE WORKSへの通知文の取得に失敗しました: %w", err)
	}
	if messageSetting == nil {
		return LineWorksMessagePreviewResult{}, fmt.Errorf("通知文が見つかりません")
	}

	claims, meeting, pairing, lineWorksIDs, err := previewSample(input.Audience)
	if err != nil {
		return LineWorksMessagePreviewResult{}, err
	}
	message, cutFailed := previewCutBlocks(input.Content, messageSetting.Kind, claims, pairing, lineWorksIDs)
	if cutFailed {
		return LineWorksMessagePreviewResult{CutFailed: true}, nil
	}
	text := uc.embededdingMessageTemplate(message, claims, meeting, pairing, true)
	return LineWorksMessagePreviewResult{Text: text}, nil
}

func previewCutBlocks(message string, kind valueobject.LineWorksMessageKind, claims *auth.CustomClaims, pairing *entity.Pairing, lineWorksIDs []string) (string, bool) {
	roleKind := kind == valueobject.LineWorksMessageKindCreateMeetingByManual ||
		kind == valueobject.LineWorksMessageKindCreateMeetingByAuto ||
		kind == valueobject.LineWorksMessageKindSetImplementDate ||
		kind == valueobject.LineWorksMessageKindClearImplementDate
	if !roleKind || !messageHasRoleBlocks(message) {
		return message, false
	}
	senderKind, ok := senderKindForMessageCut(claims, pairing, lineWorksIDs)
	if !ok {
		return message, false
	}
	cut, err := cutOfControlSyntax(message, senderKind)
	if err != nil {
		return "", true
	}
	return cut, false
}

func previewSample(audience string) (*auth.CustomClaims, *entity.Meeting, *entity.Pairing, []string, error) {
	mentor := &entity.User{Name: "メンタ 太郎", LineWorksID: previewMentorLW}
	mentor.ID = 1
	mentee := &entity.User{Name: "メンティ 花子", LineWorksID: previewMenteeLW}
	mentee.ID = 2
	pairing := &entity.Pairing{MentorID: mentor.ID, MenteeID: mentee.ID, Mentor: mentor, Mentee: mentee}
	claims := &auth.CustomClaims{UserID: 3, Name: "更新 次郎", Email: "jiro.boss@example.com"}
	now := time.Now()
	meeting := &entity.Meeting{
		UUID:        uuid.MustParse("00000000-0000-4000-8000-000000000001"),
		ScheduledAt: now,
	}
	switch audience {
	case previewAudienceMentor:
		return claims, meeting, pairing, []string{previewMentorLW}, nil
	case previewAudienceMentee:
		return claims, meeting, pairing, []string{previewMenteeLW}, nil
	default:
		return nil, nil, nil, nil, fmt.Errorf("プレビューの宛先が不正です")
	}
}
