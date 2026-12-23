package valueobject

import "fmt"

type LineWorksMessageKind int

const (
	LineWorksMessageKindUnsubmitted LineWorksMessageKind = iota + 1
	LineWorksMessageKindNotConducted
	LineWorksMessageKindSubmit
	LineWorksMessageKindCancelSubmitted
	LineWorksMessageKindCreateMeetingByManual
	LineWorksMessageKindCreateMeetingByAuto
	LineWorksMessageKindSetImplementDate
	LineWorksMessageKindClearImplementDate
)

func (k LineWorksMessageKind) IsValid() bool {
	switch k {
	case LineWorksMessageKindUnsubmitted, LineWorksMessageKindSubmit, LineWorksMessageKindNotConducted, LineWorksMessageKindCancelSubmitted, LineWorksMessageKindCreateMeetingByManual, LineWorksMessageKindCreateMeetingByAuto, LineWorksMessageKindSetImplementDate, LineWorksMessageKindClearImplementDate:
		return true
	default:
		return false
	}
}

func (k LineWorksMessageKind) Int() int {
	return int(k)
}

func LineWorksMessageKindFromTitle(title string) (LineWorksMessageKind, bool) {
	switch title {
	case "未提出":
		return LineWorksMessageKindUnsubmitted, true
	case "提出":
		return LineWorksMessageKindSubmit, true
	case "未実施":
		return LineWorksMessageKindNotConducted, true
	case "提出取消":
		return LineWorksMessageKindCancelSubmitted, true
	case "面談作成(手動)":
		return LineWorksMessageKindCreateMeetingByManual, true
	case "面談作成(自動)":
		return LineWorksMessageKindCreateMeetingByAuto, true
	case "面談日設定":
		return LineWorksMessageKindSetImplementDate, true
	case "面談日削除":
		return LineWorksMessageKindClearImplementDate, true
	default:
		return 0, false
	}
}

func (k LineWorksMessageKind) DefaultTitle() string {
	switch k {
	case LineWorksMessageKindUnsubmitted:
		return "未提出"
	case LineWorksMessageKindSubmit:
		return "提出"
	case LineWorksMessageKindNotConducted:
		return "未実施"
	case LineWorksMessageKindCancelSubmitted:
		return "提出取消"
	case LineWorksMessageKindCreateMeetingByManual:
		return "面談作成(手動)"
	case LineWorksMessageKindCreateMeetingByAuto:
		return "面談作成(自動)"
	case LineWorksMessageKindSetImplementDate:
		return "面談日設定"
	case LineWorksMessageKindClearImplementDate:
		return "面談日削除"
	default:
		return ""
	}
}

func (k LineWorksMessageKind) DefaultContent() (string, bool) {
	switch k {
	case LineWorksMessageKindUnsubmitted:
		return "[year]年[month]月のログが未提出です。", true
	case LineWorksMessageKindSubmit:
		return "[mentee]さんが[month]月のログを提出しました。", true
	case LineWorksMessageKindNotConducted:
		return "[year]年[month]月の面談が未実施です。", true
	case LineWorksMessageKindCancelSubmitted:
		return "[mentee]さんが[month]月のログの提出を取り消しました。", true
	case LineWorksMessageKindCreateMeetingByManual:
		return "[month]月の面談が作成されました。", true
	case LineWorksMessageKindCreateMeetingByAuto:
		return "[month]月の面談が作成されました。", true
	case LineWorksMessageKindSetImplementDate:
		return "[upd_name]さんが[month]月の面談実施日を設定しました。", true
	case LineWorksMessageKindClearImplementDate:
		return "{#mentor}\n[mentee]さんが面談実施日を削除しました。\n{/mentor}\n{#mentee}\n[mentor]さんが面談実施日を削除しました。\n{/mentee}", true
	default:
		return "", false
	}
}

func ParseLineWorksMessageKind(n int) (LineWorksMessageKind, error) {
	k := LineWorksMessageKind(n)
	if !k.IsValid() {
		return 0, fmt.Errorf("invalid line works message kind: %d", n)
	}
	return k, nil
}
