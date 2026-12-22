package planning_usecase

import (
	"testing"

	outputmodel "growlink/internal/application/model/output_model"
	"growlink/internal/domain/entity"
	repomock "growlink/internal/domain/interface/repository/mock"
	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestApplyOrgPickToDirectory_SystemAdmin(t *testing.T) {
	uc := &PlanningAccessUsecase{}
	out := &PlanningDirectoryResponse{
		Departments: []outputmodel.DepartmentOutput{
			{ID: 1, UUID: "d1", Name: "A"},
		},
		Teams: []PlanningDirectoryTeam{
			{UUID: "t1", Name: "Team", DepartmentUuid: "d1"},
		},
	}
	err := uc.ApplyOrgPickToDirectory(out, 1, valueobject.SystemRoleAdmin)
	require.NoError(t, err)
	require.True(t, out.CanOrgPick)
	require.Len(t, out.OrgPickDepartments, 1)
	require.Len(t, out.OrgPickTeams, 1)
}

func TestApplyOrgPickToDirectory_NoOrgRole(t *testing.T) {
	ctrl := gomock.NewController(t)
	deptMember := repomock.NewMockDepartmentMemberRepository(ctrl)
	deptMember.EXPECT().GetByUserID(uint(7)).Return([]entity.DepartmentMember{
		{DepartmentID: 1, UserID: 7, IsHead: false, IsManager: false},
	}, nil)
	hierarchy := repomock.NewMockDepartmentHierarchyRepository(ctrl)
	hierarchy.EXPECT().GetAll().Return(nil, nil)

	uc := &PlanningAccessUsecase{
		deptMemberRepo: deptMember,
		hierarchyRepo:  hierarchy,
	}
	out := &PlanningDirectoryResponse{
		Departments: []outputmodel.DepartmentOutput{{ID: 1, UUID: "d1", Name: "A"}},
		Teams:       []PlanningDirectoryTeam{{UUID: "t1", DepartmentUuid: "d1"}},
	}
	err := uc.ApplyOrgPickToDirectory(out, 7, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.False(t, out.CanOrgPick)
	require.Empty(t, out.OrgPickDepartments)
	require.Empty(t, out.OrgPickTeams)
}

func TestApplyOrgPickToDirectory_HeadIncludesDescendants(t *testing.T) {
	ctrl := gomock.NewController(t)
	const (
		rootID   = uint(1)
		childID  = uint(2)
		viewerID = uint(10)
	)
	rootUUID := uuid.New().String()
	childUUID := uuid.New().String()

	deptMember := repomock.NewMockDepartmentMemberRepository(ctrl)
	deptMember.EXPECT().GetByUserID(viewerID).Return([]entity.DepartmentMember{
		{DepartmentID: rootID, UserID: viewerID, IsHead: true},
	}, nil)
	hierarchy := repomock.NewMockDepartmentHierarchyRepository(ctrl)
	hierarchy.EXPECT().GetAll().Return([]entity.DepartmentHierarchy{
		{ParentDepartmentID: rootID, ChildDepartmentID: childID},
	}, nil)

	uc := &PlanningAccessUsecase{
		deptMemberRepo: deptMember,
		hierarchyRepo:  hierarchy,
	}
	out := &PlanningDirectoryResponse{
		Departments: []outputmodel.DepartmentOutput{
			{ID: rootID, UUID: rootUUID, Name: "Root"},
			{ID: childID, UUID: childUUID, Name: "Child"},
			{ID: 99, UUID: "other", Name: "Other"},
		},
		Teams: []PlanningDirectoryTeam{
			{UUID: "t-root", DepartmentUuid: rootUUID},
			{UUID: "t-child", DepartmentUuid: childUUID},
			{UUID: "t-other", DepartmentUuid: "other"},
		},
	}
	err := uc.ApplyOrgPickToDirectory(out, viewerID, valueobject.SystemRoleNone)
	require.NoError(t, err)
	require.True(t, out.CanOrgPick)
	require.Len(t, out.OrgPickDepartments, 2)
	require.Len(t, out.OrgPickTeams, 2)
}
