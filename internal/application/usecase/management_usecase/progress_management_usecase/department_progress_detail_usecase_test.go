package progress_mng_usecase

import (
	"testing"
	"time"

	"growlink/internal/domain/entity"
	repomock "growlink/internal/domain/interface/repository/mock"
	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"gorm.io/gorm"
)

func meetingForPairDetail(
	meetingID, pairingID, menteeID uint,
	status valueobject.MeetingStatus,
	at time.Time,
	mentorName, menteeName string,
) entity.Meeting {
	return entity.Meeting{
		ID:            meetingID,
		PairingID:     pairingID,
		Status:        status,
		ImplementedAt: &at,
		Pairing: &entity.Pairing{
			ID:       pairingID,
			MenteeID: menteeID,
			Mentor:   &entity.User{Name: mentorName},
			Mentee:   &entity.User{Name: menteeName},
		},
	}
}

func TestDetail_DepartmentDirectMembersOnly(t *testing.T) {
	deptUUID := uuid.New()
	now := time.Date(2026, 11, 15, 0, 0, 0, 0, time.Local)
	outOfRange := time.Date(2025, 12, 1, 0, 0, 0, 0, time.Local)
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local)
	to := time.Date(2026, 11, 30, 23, 59, 59, 0, time.Local)

	ctrl := gomock.NewController(t)
	dept := repomock.NewMockDepartmentRepository(ctrl)
	dept.EXPECT().GetByUUID(deptUUID).Return(&entity.Department{
		Model: gorm.Model{ID: 1},
		UUID:  deptUUID,
		Name:  "本部",
	}, nil)
	deptMem := repomock.NewMockDepartmentMemberRepository(ctrl)
	deptMem.EXPECT().GetByDepartmentIDUnscoped(uint(1)).Return([]entity.DepartmentMember{
		{DepartmentID: 1, UserID: 10},
	}, nil)

	meeting := repomock.NewMockMeetingRepository(ctrl)
	meeting.EXPECT().GetAll().Return([]entity.Meeting{
		meetingForPairDetail(1, 1, 10, valueobject.MeetingStatusDone, now, "Mentor A", "Mentee HQ"),
		meetingForPairDetail(2, 2, 20, valueobject.MeetingStatusPending, now, "Mentor B", "Mentee Child"),
		meetingForPairDetail(3, 3, 10, valueobject.MeetingStatusDraft, outOfRange, "Mentor A", "Mentee HQ"),
	}, nil)

	uc := NewProgressViewer(meeting, &stubReferable{}, nil, dept, nil, deptMem, nil, nil)
	got, err := uc.Detail(progressTargetDepartment, deptUUID.String(), ProgressFilter{
		SystemRole: valueobject.SystemRoleAdmin,
		From:       &from,
		To:         &to,
	})
	require.NoError(t, err)
	require.Equal(t, "本部", got.Name)
	require.Len(t, got.Pairings, 1)
	require.Equal(t, "done", got.Pairings[0].Status)
	require.Equal(t, "2026年11月15日", got.Pairings[0].ImplementedAt)
	require.Equal(t, "Mentee HQ", got.Pairings[0].MenteeName)
}

func TestDetail_TeamMembersOnly(t *testing.T) {
	teamUUID := uuid.New()
	now := time.Date(2026, 11, 20, 0, 0, 0, 0, time.Local)

	ctrl := gomock.NewController(t)
	team := repomock.NewMockTeamRepository(ctrl)
	team.EXPECT().GetByUUID(teamUUID).Return(&entity.Team{
		ID:   100,
		Name: "Aチーム",
	}, nil)
	teamMem := repomock.NewMockTeamMemberRepository(ctrl)
	teamMem.EXPECT().GetByTeamID(uint(100)).Return([]entity.TeamMember{
		{TeamID: 100, MemberID: 30},
	}, nil)

	meeting := repomock.NewMockMeetingRepository(ctrl)
	meeting.EXPECT().GetAll().Return([]entity.Meeting{
		meetingForPairDetail(1, 1, 30, valueobject.MeetingStatusSubmitted, now, "M1", "T Member"),
		meetingForPairDetail(2, 2, 99, valueobject.MeetingStatusDone, now, "M2", "Other"),
	}, nil)

	uc := NewProgressViewer(meeting, &stubReferable{}, nil, nil, nil, nil, team, teamMem)
	got, err := uc.Detail(progressTargetTeam, teamUUID.String(), ProgressFilter{
		SystemRole: valueobject.SystemRoleAdmin,
	})
	require.NoError(t, err)
	require.Equal(t, "Aチーム", got.Name)
	require.Len(t, got.Pairings, 1)
	require.Equal(t, "submitted", got.Pairings[0].Status)
}
