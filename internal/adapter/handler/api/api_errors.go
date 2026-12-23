package api

import (
	"errors"
	"net/http"
	"strings"
	"unicode"

	template_mng_usecase "growlink/internal/application/usecase/management_usecase/template_management_usecase"
	meeting_usecase "growlink/internal/application/usecase/meeting_usecase"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

const (
	MsgInvalidInput       = "入力内容が間違っています"
	MsgInvalidUUID        = "指定が間違っています"
	MsgNotFound           = "対象が見つかりません"
	MsgUserNotFound       = "ユーザが見つかりません"
	MsgUnauthorized       = "ログインが必要です"
	MsgForbidden          = "この操作を行う権限がありません"
	MsgInvalidFile        = "ファイルが間違っています"
	MsgInvalidMethod      = "認証方式が間違っています"
	MsgAccountSuspended   = "アカウントは停止されています"
	MsgSessionTimeout     = "セッションの有効期限が切れています。再度ログインしてください"
	MsgInvalidScheduledAt = "実施予定日が間違っています"
	MsgInvalidDateFrom    = "開始日が間違っています"
	MsgInvalidDateTo      = "終了日が間違っています"
	MsgDateRangeInverted  = "開始日は終了日以前にしてください"
	MsgInvalidWeek        = "週の指定が間違っています"
	MsgInvalidWeekday     = "曜日の指定が間違っています"
	MsgMentorRequired     = "メンターが入力されていません"
	MsgTargetsRequired    = "対象が入力されていません"
	MsgTargetUUIDRequired = "対象の指定が間違っています"
	MsgMeetingsRequired   = "ミーティングが選択されていません"
	MsgInvalidTemplateID  = "テンプレートの指定が間違っています"
	MsgInvalidSharerUUID  = "共有者の指定が間違っています"
	MsgInvalidStatus      = "ステータスの指定が間違っています"
	MsgInvalidPage        = "ページ指定が間違っています"
	MsgInvalidPageSize    = "表示件数の指定が間違っています"
	MsgInvalidDir         = "並び順の指定が間違っています"
	MsgInvalidAccountSt   = "アカウント状態の指定が間違っています"
	MsgInvalidDeleted     = "削除条件の指定が間違っています"
	MsgUUIDRequired       = "指定が入力されていません"
	MsgUUIDMismatch       = "指定が一致しません"
	MsgAnswerUUIDRequired = "回答の指定が入力されていません"
	MsgPairingNotFound    = "ペアが見つかりません"
	MsgTemplateLocked     = "ロックされているため編集・削除できません"
	MsgProgressDateFormat = "開始日と終了日は YYYY-MM-DD 形式で指定してください"
	MsgProgressTargetKind = "対象の種類が間違っています"
	MsgProgressGroup      = "集計単位の指定が間違っています"
	MsgMeetingListTarget  = "表示対象の指定が間違っています"
)

func WriteAPIError(c *echo.Context, status int, message string) error {
	return c.JSON(status, map[string]string{"error": message})
}

func writeAPIError(c *echo.Context, status int, message string) error {
	return WriteAPIError(c, status, message)
}

func WriteAPIErrorFromErr(c *echo.Context, status int, err error, fallback string) error {
	return writeAPIErrorFromErr(c, status, err, fallback)
}

func writeAPIErrorFromErr(c *echo.Context, status int, err error, fallback string) error {
	if err == nil {
		return writeAPIError(c, status, fallback)
	}
	return writeAPIError(c, status, userFacingError(err, fallback))
}

func UserFacingError(err error, fallback string) string {
	return userFacingError(err, fallback)
}

func userFacingError(err error, fallback string) string {
	if err == nil {
		return fallback
	}
	if msg, ok := mapSentinelError(err); ok {
		return msg
	}
	msg := strings.TrimSpace(err.Error())
	if msg == "" {
		return fallback
	}
	if mapped, ok := mapExactEnglishError(msg); ok {
		return mapped
	}
	if strings.HasPrefix(msg, "invalid template input: ") {
		return strings.TrimPrefix(msg, "invalid template input: ")
	}
	if stripped := stripWrappedUserMessage(msg); stripped != msg {
		return stripped
	}
	if hasJapanese(msg) && !looksLikeInternalEnglish(msg) {
		return msg
	}
	return fallback
}

func mapSentinelError(err error) (string, bool) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return MsgNotFound, true
	case errors.Is(err, meeting_usecase.ErrMeetingForbidden):
		return MsgForbidden, true
	case errors.Is(err, meeting_usecase.ErrRequireAnswerNotAnswered):
		return err.Error(), true
	case errors.Is(err, template_mng_usecase.ErrInvalidTemplateInput):
		raw := err.Error()
		if strings.HasPrefix(raw, "invalid template input: ") {
			return strings.TrimPrefix(raw, "invalid template input: "), true
		}
		return "テンプレートの入力内容が間違っています", true
	case errors.Is(err, template_mng_usecase.ErrTemplateLocked):
		return MsgTemplateLocked, true
	case errors.Is(err, template_mng_usecase.ErrTemplatePermissionDenied):
		return MsgForbidden, true
	default:
		return "", false
	}
}

func mapExactEnglishError(msg string) (string, bool) {
	switch msg {
	case "invalid request":
		return MsgInvalidInput, true
	case "invalid uuid", "invalid user uuid", "invalid department uuid":
		return MsgInvalidUUID, true
	case "invalid sharer uuid", "invalid sharer uuids", "invalid meeting uuid":
		return MsgInvalidSharerUUID, true
	case "invalid templateUuid":
		return MsgInvalidTemplateID, true
	case "not found":
		return MsgNotFound, true
	case "user not found":
		return MsgUserNotFound, true
	case "unauthorized":
		return MsgUnauthorized, true
	case "forbidden", "permission denied":
		return MsgForbidden, true
	case "invalid file":
		return MsgInvalidFile, true
	case "invalid method":
		return MsgInvalidMethod, true
	case "invalid scheduledAt":
		return MsgInvalidScheduledAt, true
	case "invalid from":
		return MsgInvalidDateFrom, true
	case "invalid to":
		return MsgInvalidDateTo, true
	case "from must not be after to":
		return MsgDateRangeInverted, true
	case "week must be between 1 and 5":
		return MsgInvalidWeek, true
	case "weekday must be between 0 and 6":
		return MsgInvalidWeekday, true
	case "mentorUuid is required":
		return MsgMentorRequired, true
	case "targets are required":
		return MsgTargetsRequired, true
	case "targetUuid is required":
		return MsgTargetUUIDRequired, true
	case "meetingUUIDs required":
		return MsgMeetingsRequired, true
	case "invalid status":
		return MsgInvalidStatus, true
	case "invalid page":
		return MsgInvalidPage, true
	case "invalid page size":
		return MsgInvalidPageSize, true
	case "invalid dir":
		return MsgInvalidDir, true
	case "invalid account status":
		return MsgInvalidAccountSt, true
	case "invalid deleted":
		return MsgInvalidDeleted, true
	case "uuid is required":
		return MsgUUIDRequired, true
	case "uuid mismatch":
		return MsgUUIDMismatch, true
	case "answerUuid is required":
		return MsgAnswerUUIDRequired, true
	case "pairing not found":
		return MsgPairingNotFound, true
	case "account suspended":
		return MsgAccountSuspended, true
	case "session timeout":
		return MsgSessionTimeout, true
	default:
		if strings.HasPrefix(msg, "uuids must be at most") {
			return "一度に指定できるユーザ数が多すぎます", true
		}
		return "", false
	}
}

func stripWrappedUserMessage(msg string) string {
	if idx := strings.Index(msg, ": "); idx > 0 {
		head := msg[:idx]
		if hasJapanese(head) {
			return head
		}
	}
	return msg
}

func hasJapanese(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han) {
			return true
		}
	}
	return false
}

func looksLikeInternalEnglish(msg string) bool {
	lower := strings.ToLower(msg)
	switch {
	case strings.Contains(lower, " is not configured"),
		strings.Contains(lower, "repository"),
		strings.Contains(lower, "goroutine"),
		strings.HasPrefix(lower, "unexpected "):
		return true
	default:
		return false
	}
}

func apiUUIDResolveError(c *echo.Context, err error) error {
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return writeAPIError(c, http.StatusNotFound, MsgNotFound)
		}
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	return nil
}

func managementUUIDResolveError(c *echo.Context, err error) error {
	return apiUUIDResolveError(c, err)
}

func userFacingLoginError(err error) string {
	if err == nil {
		return "ログインに失敗しました"
	}
	msg := userFacingError(err, "ログインに失敗しました")
	if msg == MsgInvalidInput || msg == MsgInvalidUUID {
		return "ログインに失敗しました"
	}
	return msg
}
