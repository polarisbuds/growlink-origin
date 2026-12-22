package progress_mng_usecase

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	outputmodel "growlink/internal/application/model/output_model"
	"growlink/internal/domain/entity"
	logutils "growlink/internal/shared/logUtils"
	"growlink/internal/shared/utils"

	"github.com/google/uuid"
)

const (
	progressTargetDepartment = "department"
	progressTargetTeam       = "team"
)

func usersInDepartmentDirect(members []entity.DepartmentMember) map[uint]struct{} {
	users := map[uint]struct{}{}
	for i := range members {
		m := members[i]
		if m.UserID > 0 {
			users[m.UserID] = struct{}{}
		}
	}
	return users
}

func meetingDetailRow(m entity.Meeting) outputmodel.ProgressDepartmentDetailPairMeetingOutput {
	out := outputmodel.ProgressDepartmentDetailPairMeetingOutput{
		Status: m.Status.String(),
	}
	if !m.ScheduledAt.IsZero() {
		n := utils.NormalizeScheduledAt(m.ScheduledAt)
		if utils.IsMonthOnlySchedule(n) {
			out.ImplementedAt = n.Format("2006年01月")
		} else {
			out.ImplementedAt = n.Format("2006年01月02日")
		}
	}
	if m.Pairing == nil {
		return out
	}
	if m.Pairing.Mentor != nil {
		out.MentorName = m.Pairing.Mentor.Name
		out.MentorUUID = m.Pairing.Mentor.UUID.String()
		out.MentorIconURI = m.Pairing.Mentor.ImageURI
		out.MentorIsSuspended = m.Pairing.Mentor.Suspended
		out.MentorIsDeleted = m.Pairing.Mentor.DeletedAt.Valid
	}
	if m.Pairing.Mentee != nil {
		out.MenteeName = m.Pairing.Mentee.Name
		out.MenteeUUID = m.Pairing.Mentee.UUID.String()
		out.MenteeIconURI = m.Pairing.Mentee.ImageURI
		out.MenteeIsSuspended = m.Pairing.Mentee.Suspended
		out.MenteeIsDeleted = m.Pairing.Mentee.DeletedAt.Valid
	}
	return out
}

func sortDetailMeetings(rows []outputmodel.ProgressDepartmentDetailPairMeetingOutput, meetings []entity.Meeting) {
	type keyed struct {
		row outputmodel.ProgressDepartmentDetailPairMeetingOutput
		at  time.Time
		id  uint
	}
	keyedRows := make([]keyed, len(meetings))
	for i := range meetings {
		keyedRows[i] = keyed{
			row: rows[i],
			id:  meetings[i].ID,
		}
		keyedRows[i].at = meetings[i].ScheduledAt
	}
	slices.SortFunc(keyedRows, func(a, b keyed) int {
		if a.at.Before(b.at) {
			return -1
		}
		if a.at.After(b.at) {
			return 1
		}
		if a.id < b.id {
			return -1
		}
		if a.id > b.id {
			return 1
		}
		return 0
	})
	for i := range keyedRows {
		rows[i] = keyedRows[i].row
	}
}

func (uc *ProgressViewer) Detail(targetKind, targetUUID string, filter ProgressFilter) (ret0 *outputmodel.ProgressDepartmentDetailOutput, err error) {
	const op = "progress_mng_usecase.Detail"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.String("target_kind", targetKind),
		slog.String("target_uuid", targetUUID),
		slog.Uint64("user_id", uint64(filter.ViewerID)),
	)
	defer func() {
		done(err)
	}()
	if uc.meetingRepo == nil {
		return nil, fmt.Errorf("進捗詳細の取得に必要なリポジトリが設定されていません")
	}
	parsed, err := uuid.Parse(targetUUID)
	if err != nil {
		return nil, fmt.Errorf("uuid が不正です")
	}

	var name string
	var rawUsers map[uint]struct{}
	switch targetKind {
	case progressTargetDepartment:
		if uc.deptRepo == nil || uc.deptMemberRepo == nil {
			return nil, fmt.Errorf("部署の進捗詳細に必要なリポジトリが設定されていません")
		}
		dept, err := uc.deptRepo.GetByUUID(parsed)
		if err != nil || dept == nil {
			return nil, fmt.Errorf("部署が見つかりません")
		}
		name = dept.Name
		members, err := uc.deptMemberRepo.GetByDepartmentIDUnscoped(dept.ID)
		if err != nil {
			return nil, fmt.Errorf("部署メンバー取得に失敗しました: %w", err)
		}
		rawUsers = usersInDepartmentDirect(members)
	case progressTargetTeam:
		if uc.teamRepo == nil || uc.teamMemberRepo == nil {
			return nil, fmt.Errorf("チームの進捗詳細に必要なリポジトリが設定されていません")
		}
		team, err := uc.teamRepo.GetByUUID(parsed)
		if err != nil || team == nil {
			return nil, fmt.Errorf("チームが見つかりません")
		}
		name = team.Name
		members, err := uc.teamMemberRepo.GetByTeamID(team.ID)
		if err != nil {
			return nil, fmt.Errorf("チームメンバー取得に失敗しました: %w", err)
		}
		rawUsers = usersInTeam(team.ID, map[uint][]entity.TeamMember{team.ID: members})
	default:
		return nil, fmt.Errorf("targetKind が不正です")
	}

	// TODO; 分析者の権限でのみ表示されるタブのため、こちらの処理は不要かも
	visible, err := uc.visibleUserIDs(filter)
	if err != nil {
		return nil, fmt.Errorf("参照権限取得に失敗しました: %w", err)
	}
	users := intersectUsers(rawUsers, visible)
	if len(users) == 0 && visible != nil {
		return &outputmodel.ProgressDepartmentDetailOutput{
			UUID:     targetUUID,
			Name:     name,
			Pairings: []outputmodel.ProgressDepartmentDetailPairMeetingOutput{},
		}, nil
	}
	menteeInSet := map[uint]bool{}
	for id := range users {
		menteeInSet[id] = true
	}

	meetings, err := uc.meetingRepo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("面談一覧の取得に失敗しました: %w", err)
	}

	matched := make([]entity.Meeting, 0)
	for i := range meetings {
		m := meetings[i]
		if !meetingInDateRange(m, filter) {
			continue
		}
		menteeID := uint(0)
		if m.Pairing != nil {
			menteeID = m.Pairing.MenteeID
		}
		if menteeID == 0 || !menteeInSet[menteeID] {
			continue
		}
		matched = append(matched, m)
	}

	rows := make([]outputmodel.ProgressDepartmentDetailPairMeetingOutput, len(matched))
	for i := range matched {
		rows[i] = meetingDetailRow(matched[i])
	}
	sortDetailMeetings(rows, matched)

	return &outputmodel.ProgressDepartmentDetailOutput{
		UUID:     targetUUID,
		Name:     name,
		Pairings: rows,
	}, nil
}
