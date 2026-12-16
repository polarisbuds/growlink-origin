package org_admin_usecase

import (
	"testing"

	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	repomock "growlink/internal/domain/interface/repository/mock"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type passthroughTransactor struct {
	dept repository_interface.DepartmentRepository
}

func (p passthroughTransactor) Do(fn func(repository_interface.TxRepos) error) error {
	return fn(repository_interface.TxRepos{Department: p.dept})
}

func orgAdminForOrderTest(deptRepo repository_interface.DepartmentRepository, hierRepo repository_interface.DepartmentHierarchyRepository) *OrgAdmin {
	return &OrgAdmin{
		deptRepo:      deptRepo,
		hierarchyRepo: hierRepo,
		tx:            passthroughTransactor{dept: deptRepo},
	}
}

func TestMoveOrder_DepartmentSameIndex(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	u1 := uuid.New()
	deptRepo := repomock.NewMockDepartmentRepository(ctrl)
	hierRepo := repomock.NewMockDepartmentHierarchyRepository(ctrl)
	deptRepo.EXPECT().GetAll().Return([]entity.Department{
		{ID: 1, UUID: u1, Name: "A", OrderNo: 1},
		{ID: 2, Name: "B", OrderNo: 2},
	}, nil)
	hierRepo.EXPECT().GetAll().Return(nil, nil)
	uc := orgAdminForOrderTest(deptRepo, hierRepo)
	err := uc.MoveOrder(MoveOrgOrderInput{Kind: "department", UUID: u1.String(), Index: 0})
	require.Error(t, err)
}

func TestMoveOrder_DepartmentIndexOutOfRange(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	u1 := uuid.New()
	deptRepo := repomock.NewMockDepartmentRepository(ctrl)
	hierRepo := repomock.NewMockDepartmentHierarchyRepository(ctrl)
	deptRepo.EXPECT().GetAll().Return([]entity.Department{
		{ID: 1, UUID: u1, Name: "A", OrderNo: 1},
	}, nil)
	hierRepo.EXPECT().GetAll().Return(nil, nil)
	uc := orgAdminForOrderTest(deptRepo, hierRepo)
	err := uc.MoveOrder(MoveOrgOrderInput{Kind: "department", UUID: u1.String(), Index: 2})
	require.Error(t, err)
}

func TestMoveOrder_DepartmentMoveToIndex0(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	u1, u2 := uuid.New(), uuid.New()
	deptRepo := repomock.NewMockDepartmentRepository(ctrl)
	hierRepo := repomock.NewMockDepartmentHierarchyRepository(ctrl)
	deptRepo.EXPECT().GetAll().Return([]entity.Department{
		{ID: 1, UUID: u1, Name: "A", OrderNo: 1},
		{ID: 2, UUID: u2, Name: "B", OrderNo: 2},
	}, nil)
	hierRepo.EXPECT().GetAll().Return(nil, nil)
	deptRepo.EXPECT().UpdateByID(gomock.Any()).DoAndReturn(func(d *entity.Department) error {
		require.Equal(t, uint(2), d.ID)
		require.Equal(t, uint(1), d.OrderNo)
		return nil
	})
	deptRepo.EXPECT().UpdateByID(gomock.Any()).DoAndReturn(func(d *entity.Department) error {
		require.Equal(t, uint(1), d.ID)
		require.Equal(t, uint(2), d.OrderNo)
		return nil
	})
	uc := orgAdminForOrderTest(deptRepo, hierRepo)
	err := uc.MoveOrder(MoveOrgOrderInput{Kind: "department", UUID: u2.String(), Index: 0})
	require.NoError(t, err)
}

func TestMoveOrder_DepartmentRenumberUnassigned(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	u1, u2 := uuid.New(), uuid.New()
	deptRepo := repomock.NewMockDepartmentRepository(ctrl)
	hierRepo := repomock.NewMockDepartmentHierarchyRepository(ctrl)
	deptRepo.EXPECT().GetAll().Return([]entity.Department{
		{ID: 1, UUID: u1, Name: "A", OrderNo: 0},
		{ID: 2, UUID: u2, Name: "B", OrderNo: 0},
	}, nil)
	hierRepo.EXPECT().GetAll().Return(nil, nil)
	gomock.InOrder(
		deptRepo.EXPECT().UpdateByID(gomock.Any()).Return(nil),
		deptRepo.EXPECT().UpdateByID(gomock.Any()).Return(nil),
		deptRepo.EXPECT().UpdateByID(gomock.Any()).Return(nil),
		deptRepo.EXPECT().UpdateByID(gomock.Any()).Return(nil),
	)
	uc := orgAdminForOrderTest(deptRepo, hierRepo)
	err := uc.MoveOrder(MoveOrgOrderInput{Kind: "department", UUID: u2.String(), Index: 0})
	require.NoError(t, err)
}
