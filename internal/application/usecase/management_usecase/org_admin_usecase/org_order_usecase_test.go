package org_admin_usecase

import (
	"testing"

	"growlink/internal/domain/entity"
	repomock "growlink/internal/domain/interface/repository/mock"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"gorm.io/gorm"
)

func TestMoveOrder_DepartmentSameIndex(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	u1 := uuid.New()
	deptRepo := repomock.NewMockDepartmentRepository(ctrl)
	hierRepo := repomock.NewMockDepartmentHierarchyRepository(ctrl)
	deptRepo.EXPECT().GetByUUID(u1).Return(&entity.Department{Model: gorm.Model{ID: 1}, UUID: u1}, nil)
	deptRepo.EXPECT().GetAll().Return([]entity.Department{
		{Model: gorm.Model{ID: 1}, UUID: u1, Name: "A", OrderNo: 1},
		{Model: gorm.Model{ID: 2}, Name: "B", OrderNo: 2},
	}, nil)
	hierRepo.EXPECT().GetAll().Return(nil, nil)
	uc := &OrgAdmin{deptRepo: deptRepo, hierarchyRepo: hierRepo}
	err := uc.MoveOrder(MoveOrgOrderInput{Kind: "department", UUID: u1.String(), Index: 0})
	require.Error(t, err)
}

func TestMoveOrder_DepartmentIndexOutOfRange(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	u1 := uuid.New()
	deptRepo := repomock.NewMockDepartmentRepository(ctrl)
	hierRepo := repomock.NewMockDepartmentHierarchyRepository(ctrl)
	deptRepo.EXPECT().GetByUUID(u1).Return(&entity.Department{Model: gorm.Model{ID: 1}, UUID: u1}, nil)
	deptRepo.EXPECT().GetAll().Return([]entity.Department{
		{Model: gorm.Model{ID: 1}, UUID: u1, Name: "A", OrderNo: 1},
	}, nil)
	hierRepo.EXPECT().GetAll().Return(nil, nil)
	uc := &OrgAdmin{deptRepo: deptRepo, hierarchyRepo: hierRepo}
	err := uc.MoveOrder(MoveOrgOrderInput{Kind: "department", UUID: u1.String(), Index: 2})
	require.Error(t, err)
}

func TestMoveOrder_DepartmentMoveToIndex0(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	u1, u2 := uuid.New(), uuid.New()
	deptRepo := repomock.NewMockDepartmentRepository(ctrl)
	hierRepo := repomock.NewMockDepartmentHierarchyRepository(ctrl)
	deptRepo.EXPECT().GetByUUID(u2).Return(&entity.Department{Model: gorm.Model{ID: 2}, UUID: u2}, nil)
	deptRepo.EXPECT().GetAll().Return([]entity.Department{
		{Model: gorm.Model{ID: 1}, UUID: u1, Name: "A", OrderNo: 1},
		{Model: gorm.Model{ID: 2}, UUID: u2, Name: "B", OrderNo: 2},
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
	uc := &OrgAdmin{deptRepo: deptRepo, hierarchyRepo: hierRepo}
	err := uc.MoveOrder(MoveOrgOrderInput{Kind: "department", UUID: u2.String(), Index: 0})
	require.NoError(t, err)
}

func TestMoveOrder_DepartmentRenumberUnassigned(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	u1, u2 := uuid.New(), uuid.New()
	deptRepo := repomock.NewMockDepartmentRepository(ctrl)
	hierRepo := repomock.NewMockDepartmentHierarchyRepository(ctrl)
	deptRepo.EXPECT().GetByUUID(u2).Return(&entity.Department{Model: gorm.Model{ID: 2}, UUID: u2}, nil)
	deptRepo.EXPECT().GetAll().Return([]entity.Department{
		{Model: gorm.Model{ID: 1}, UUID: u1, Name: "A", OrderNo: 0},
		{Model: gorm.Model{ID: 2}, UUID: u2, Name: "B", OrderNo: 0},
	}, nil)
	hierRepo.EXPECT().GetAll().Return(nil, nil)
	gomock.InOrder(
		deptRepo.EXPECT().UpdateByID(gomock.Any()).Return(nil),
		deptRepo.EXPECT().UpdateByID(gomock.Any()).Return(nil),
		deptRepo.EXPECT().UpdateByID(gomock.Any()).Return(nil),
		deptRepo.EXPECT().UpdateByID(gomock.Any()).Return(nil),
	)
	uc := &OrgAdmin{deptRepo: deptRepo, hierarchyRepo: hierRepo}
	err := uc.MoveOrder(MoveOrgOrderInput{Kind: "department", UUID: u2.String(), Index: 0})
	require.NoError(t, err)
}
