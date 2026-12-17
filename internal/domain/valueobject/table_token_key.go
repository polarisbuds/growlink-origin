package valueobject

import "fmt"

type TableTokenKey int

const (
	AnswerCommentsToken TableTokenKey = iota
	AnswersToken
	DepartmentHierarchiesToken
	DepartmentMembersToken
	DepartmentsToken
	LineWorksMessageSettingsToken
	MeetingCommentsToken
	MeetingSharersToken
	MeetingsToken
	PairingSharersToken
	PairingsToken
	RolesToken
	SystemSettingsToken
	TeamMembersToken
	TeamsToken
	TemplatesToken
	TopicsToken
	UsersToken
)

func (tt TableTokenKey) String() string {
	switch tt {
	case AnswerCommentsToken:
		return "table:answer_comment"
	case AnswersToken:
		return "table:answer"
	case DepartmentHierarchiesToken:
		return "table:department_hierarchie"
	case DepartmentMembersToken:
		return "table:department_member"
	case DepartmentsToken:
		return "table:department"
	case LineWorksMessageSettingsToken:
		return "table:line_works_message_setting"
	case MeetingCommentsToken:
		return "table:meeting_comment"
	case MeetingSharersToken:
		return "table:meeting_sharer"
	case MeetingsToken:
		return "table:meeting"
	case PairingSharersToken:
		return "table:pairing_sharer"
	case PairingsToken:
		return "table:pairing"
	case RolesToken:
		return "table:role"
	case SystemSettingsToken:
		return "table:system_setting"
	case TeamMembersToken:
		return "table:team_member"
	case TeamsToken:
		return "table:team"
	case TemplatesToken:
		return "table:template"
	case TopicsToken:
		return "table:topic"
	case UsersToken:
		return "table:user"
	default:
		panic(fmt.Sprintf("unexpected valueobject.TableTokenKey: %#v", tt))
	}
}
