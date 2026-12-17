package planning_usecase

import (
	"testing"

	"growlink/internal/domain/entity"
	repomock "growlink/internal/domain/interface/repository/mock"
	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"gorm.io/gorm"
)

func TestPairManagementScopeUserIDs_NoOrgRole(t *testing.T) {
	ctrl := gomock.NewController(t)
	teamMember := repomock.NewMockTeamMemberRepository(ctrl)
	teamMember.EXPECT().GetByMemberID(uint(7)).Return(nil, nil)
	teamMember.EXPECT().GetByTeamIDs([]uint{}).Return(nil, nil)

	uc := &PlanningAccessUsecase{teamMemberRepo: teamMember}

	ids, err := uc.PairManagementScopeUserIDs(7, valueobject.AuthorityGeneral, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.Empty(t, ids)
}

func TestPairManagementScopeUserIDs_TeamLeader(t *testing.T) {
	ctrl := gomock.NewController(t)
	teamMember := repomock.NewMockTeamMemberRepository(ctrl)
	teamMember.EXPECT().GetByMemberID(uint(3)).Return([]entity.TeamMember{
		{TeamID: 10, MemberID: 3, IsReader: true},
	}, nil)
	teamMember.EXPECT().GetByTeamIDs([]uint{10}).Return(map[uint][]entity.TeamMember{
		10: {
			{TeamID: 10, MemberID: 3, IsReader: true},
			{TeamID: 10, MemberID: 42, IsReader: false},
		},
	}, nil)

	uc := &PlanningAccessUsecase{teamMemberRepo: teamMember}

	ids, err := uc.PairManagementScopeUserIDs(3, valueobject.AuthorityGeneral, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.True(t, ids[42])
	require.True(t, ids[3])
}

func TestPairManagementScopeUserIDs_GeneralMentorMentees(t *testing.T) {
	ctrl := gomock.NewController(t)
	teamMember := repomock.NewMockTeamMemberRepository(ctrl)
	teamMember.EXPECT().GetByMemberID(uint(9)).Return(nil, nil)
	teamMember.EXPECT().GetByTeamIDs([]uint{}).Return(nil, nil)

	pairing := repomock.NewMockPairingRepository(ctrl)
	pairing.EXPECT().GetByMentorID(uint(9)).Return([]entity.Pairing{
		{ID: 1, MentorID: 9, MenteeID: 42},
	}, nil)
	pairing.EXPECT().GetByMenteeID(uint(9)).Return(nil, nil)

	uc := &PlanningAccessUsecase{teamMemberRepo: teamMember, pairingRepo: pairing}

	ids, err := uc.PairManagementScopeUserIDs(9, valueobject.AuthorityGeneral, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.True(t, ids[42])
}

func TestPairManagementScopeUserIDs_BossWithoutDeptRole_NoSubordinates(t *testing.T) {
	ctrl := gomock.NewController(t)
	deptMember := repomock.NewMockDepartmentMemberRepository(ctrl)
	deptMember.EXPECT().GetByUserID(uint(5)).Return([]entity.DepartmentMember{
		{DepartmentID: 1, UserID: 5, IsHead: false, IsManager: false},
	}, nil)
	hierarchy := repomock.NewMockDepartmentHierarchyRepository(ctrl)
	teamMember := repomock.NewMockTeamMemberRepository(ctrl)
	teamMember.EXPECT().GetByMemberID(uint(5)).Return(nil, nil)
	teamMember.EXPECT().GetByTeamIDs([]uint{}).Return(nil, nil)

	uc := &PlanningAccessUsecase{
		deptMemberRepo: deptMember,
		hierarchyRepo:  hierarchy,
		teamMemberRepo: teamMember,
	}

	ids, err := uc.PairManagementScopeUserIDs(5, valueobject.AuthorityBoss, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.Empty(t, ids)
}

func TestPairManagementScopeUserIDs_BossSkipsMentorMentees(t *testing.T) {
	ctrl := gomock.NewController(t)
	deptMember := repomock.NewMockDepartmentMemberRepository(ctrl)
	deptMember.EXPECT().GetByUserID(uint(9)).Return(nil, nil)
	hierarchy := repomock.NewMockDepartmentHierarchyRepository(ctrl)
	teamMember := repomock.NewMockTeamMemberRepository(ctrl)
	teamMember.EXPECT().GetByMemberID(uint(9)).Return(nil, nil)
	teamMember.EXPECT().GetByTeamIDs([]uint{}).Return(nil, nil)

	pairing := repomock.NewMockPairingRepository(ctrl)
	pairing.EXPECT().GetByMentorID(uint(9)).Return(nil, nil)
	pairing.EXPECT().GetByMenteeID(uint(9)).Return(nil, nil)

	uc := &PlanningAccessUsecase{
		deptMemberRepo: deptMember,
		hierarchyRepo:  hierarchy,
		teamMemberRepo: teamMember,
		pairingRepo:    pairing,
	}

	ids, err := uc.PairManagementScopeUserIDs(9, valueobject.AuthorityBoss, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.Empty(t, ids)
}

func TestPairManagementScopeUserIDs_ManagerIncludesHead(t *testing.T) {
	ctrl := gomock.NewController(t)
	const (
		deptID   = uint(1)
		manager  = uint(10)
		head     = uint(20)
		employee = uint(30)
	)
	deptMember := repomock.NewMockDepartmentMemberRepository(ctrl)
	deptMember.EXPECT().GetByUserID(manager).Return([]entity.DepartmentMember{
		{DepartmentID: deptID, UserID: manager, IsManager: true},
	}, nil)
	hierarchy := repomock.NewMockDepartmentHierarchyRepository(ctrl)
	hierarchy.EXPECT().GetAll().Return(nil, nil)
	deptMember.EXPECT().GetByDepartmentID(deptID).Return([]entity.DepartmentMember{
		{DepartmentID: deptID, UserID: head, IsHead: true},
		{DepartmentID: deptID, UserID: manager, IsManager: true},
		{DepartmentID: deptID, UserID: employee},
	}, nil)
	teamMember := repomock.NewMockTeamMemberRepository(ctrl)
	teamMember.EXPECT().GetByMemberID(manager).Return(nil, nil)
	teamMember.EXPECT().GetByTeamIDs([]uint{}).Return(nil, nil)

	uc := &PlanningAccessUsecase{
		deptMemberRepo: deptMember,
		hierarchyRepo:  hierarchy,
		teamMemberRepo: teamMember,
	}

	ids, err := uc.PairManagementScopeUserIDs(manager, valueobject.AuthorityGeneral, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.True(t, ids[head])
	require.True(t, ids[manager])
	require.True(t, ids[employee])
}

func TestPairManagementScopeUserIDs_HeadIncludesChildDepartmentAndTeam(t *testing.T) {
	ctrl := gomock.NewController(t)
	const (
		parentID = uint(1)
		childID  = uint(2)
		head     = uint(5)
		childEmp = uint(8)
		teamUser = uint(15)
		teamID   = uint(40)
	)
	deptMember := repomock.NewMockDepartmentMemberRepository(ctrl)
	deptMember.EXPECT().GetByUserID(head).Return([]entity.DepartmentMember{
		{DepartmentID: parentID, UserID: head, IsHead: true},
	}, nil)
	hierarchy := repomock.NewMockDepartmentHierarchyRepository(ctrl)
	hierarchy.EXPECT().GetAll().Return([]entity.DepartmentHierarchy{
		{ParentDepartmentID: parentID, ChildDepartmentID: childID},
	}, nil)
	deptMember.EXPECT().GetByDepartmentID(parentID).Return([]entity.DepartmentMember{
		{DepartmentID: parentID, UserID: head, IsHead: true},
	}, nil)
	deptMember.EXPECT().GetByDepartmentID(childID).Return([]entity.DepartmentMember{
		{DepartmentID: childID, UserID: childEmp},
	}, nil)
	teamRepo := repomock.NewMockTeamRepository(ctrl)
	teamRepo.EXPECT().GetByDepartmentID(parentID).Return(nil, nil)
	teamRepo.EXPECT().GetByDepartmentID(childID).Return([]entity.Team{
		{Model: gorm.Model{ID: teamID}, DepartmentID: childID},
	}, nil)
	teamMember := repomock.NewMockTeamMemberRepository(ctrl)
	teamMember.EXPECT().GetByTeamID(teamID).Return([]entity.TeamMember{
		{TeamID: teamID, MemberID: teamUser},
	}, nil)
	teamMember.EXPECT().GetByTeamIDs([]uint{}).Return(nil, nil)
	teamMember.EXPECT().GetByMemberID(head).Return(nil, nil)

	uc := &PlanningAccessUsecase{
		deptMemberRepo: deptMember,
		hierarchyRepo:  hierarchy,
		teamRepo:       teamRepo,
		teamMemberRepo: teamMember,
	}

	ids, err := uc.PairManagementScopeUserIDs(head, valueobject.AuthorityGeneral, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.True(t, ids[head])
	require.True(t, ids[childEmp])
	require.True(t, ids[teamUser])
}

func TestHasPairManagementAccess_UsesPairScopeNotMentor(t *testing.T) {
	ctrl := gomock.NewController(t)
	teamMember := repomock.NewMockTeamMemberRepository(ctrl)
	teamMember.EXPECT().GetByMemberID(uint(9)).Return(nil, nil)
	pairing := repomock.NewMockPairingRepository(ctrl)
	pairing.EXPECT().GetByMentorID(uint(9)).Return(nil, nil)
	pairing.EXPECT().GetByMenteeID(uint(9)).Return(nil, nil)
	teamMember.EXPECT().GetByTeamIDs([]uint{}).Return(nil, nil)

	uc := &PlanningAccessUsecase{teamMemberRepo: teamMember, pairingRepo: pairing}

	ok, err := uc.HasPairManagementAccess(9, valueobject.AuthorityGeneral, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.False(t, ok)
}

func TestHasPairManagementAccess_UsesPairScopeMentorWithMentee(t *testing.T) {
	ctrl := gomock.NewController(t)
	teamMember := repomock.NewMockTeamMemberRepository(ctrl)
	teamMember.EXPECT().GetByMemberID(uint(9)).Return(nil, nil)
	pairing := repomock.NewMockPairingRepository(ctrl)
	pairing.EXPECT().GetByMentorID(uint(9)).Return([]entity.Pairing{
		{ID: 1, MentorID: 9, MenteeID: 42},
	}, nil)
	pairing.EXPECT().GetByMenteeID(uint(9)).Return(nil, nil)
	teamMember.EXPECT().GetByTeamIDs([]uint{}).Return(nil, nil)

	uc := &PlanningAccessUsecase{teamMemberRepo: teamMember, pairingRepo: pairing}

	ok, err := uc.HasPairManagementAccess(9, valueobject.AuthorityGeneral, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.True(t, ok)
}

func TestHasPairManagementAccess_Authority_Owner(t *testing.T) {
	uc := &PlanningAccessUsecase{}

	ok, err := uc.HasPairManagementAccess(9, valueobject.AuthorityOwner, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.True(t, ok)
}

func TestPairCreationScopeUserUUIDs_AdminUnrestricted(t *testing.T) {
	uc := &PlanningAccessUsecase{}
	scope, err := uc.PairCreationScopeUserUUIDs(1, valueobject.AuthorityGeneral, valueobject.SystemRoleAdmin)
	require.NoError(t, err)
	require.Nil(t, scope)
}

func TestPairCreationScopeUserUUIDs_OwnerUnrestricted(t *testing.T) {
	uc := &PlanningAccessUsecase{}
	scope, err := uc.PairCreationScopeUserUUIDs(1, valueobject.AuthorityOwner, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.Nil(t, scope)
}

func TestPairCreationScopeUserUUIDs_MenteeOnlyEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)
	teamMember := repomock.NewMockTeamMemberRepository(ctrl)
	teamMember.EXPECT().GetByMemberID(uint(7)).Return(nil, nil)
	pairing := repomock.NewMockPairingRepository(ctrl)
	pairing.EXPECT().GetByMentorID(uint(7)).Return(nil, nil)

	uc := &PlanningAccessUsecase{teamMemberRepo: teamMember, pairingRepo: pairing}
	scope, err := uc.PairCreationScopeUserUUIDs(7, valueobject.AuthorityGeneral, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.NotNil(t, scope)
	require.Empty(t, scope)
}

func TestPairCreationScopeUserUUIDs_BossSameDepartment(t *testing.T) {
	ctrl := gomock.NewController(t)
	uuidA := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	uuidB := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	deptMember := repomock.NewMockDepartmentMemberRepository(ctrl)
	deptMember.EXPECT().GetByUserID(uint(5)).Return([]entity.DepartmentMember{
		{DepartmentID: 1, UserID: 5},
	}, nil)
	deptMember.EXPECT().GetByDepartmentIDs([]uint{1}).Return(map[uint][]entity.DepartmentMember{
		1: {
			{DepartmentID: 1, UserID: 5, User: &entity.User{Model: gorm.Model{ID: 5}, UUID: uuidA}},
			{DepartmentID: 1, UserID: 6, User: &entity.User{Model: gorm.Model{ID: 6}, UUID: uuidB}},
		},
	}, nil)

	uc := &PlanningAccessUsecase{deptMemberRepo: deptMember}
	scope, err := uc.PairCreationScopeUserUUIDs(5, valueobject.AuthorityBoss, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.True(t, scope[uuidA.String()])
	require.True(t, scope[uuidB.String()])
}

func TestPairCreationScopeUserUUIDs_TeamLeaderSameDepartment(t *testing.T) {
	ctrl := gomock.NewController(t)
	uuidPeer := uuid.MustParse("cccccccc-cccc-cccc-cccc-cccccccccccc")
	deptMember := repomock.NewMockDepartmentMemberRepository(ctrl)
	deptMember.EXPECT().GetByUserID(uint(3)).Return([]entity.DepartmentMember{
		{DepartmentID: 2, UserID: 3},
	}, nil)
	deptMember.EXPECT().GetByDepartmentIDs([]uint{2}).Return(map[uint][]entity.DepartmentMember{
		2: {
			{DepartmentID: 2, UserID: 3, User: &entity.User{Model: gorm.Model{ID: 3}, UUID: uuid.New()}},
			{DepartmentID: 2, UserID: 8, User: &entity.User{Model: gorm.Model{ID: 8}, UUID: uuidPeer}},
		},
	}, nil)
	teamMember := repomock.NewMockTeamMemberRepository(ctrl)
	teamMember.EXPECT().GetByMemberID(uint(3)).Return([]entity.TeamMember{
		{TeamID: 10, MemberID: 3, IsReader: true},
	}, nil)

	uc := &PlanningAccessUsecase{deptMemberRepo: deptMember, teamMemberRepo: teamMember}
	scope, err := uc.PairCreationScopeUserUUIDs(3, valueobject.AuthorityGeneral, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.True(t, scope[uuidPeer.String()])
}
