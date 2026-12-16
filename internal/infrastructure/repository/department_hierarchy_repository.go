package repository

import (
	"context"
	"fmt"
	"growlink/internal/domain/entity"

	"gorm.io/gorm"
)

type DepartmentHierarchyRepository struct {
	ctx context.Context
	db  *gorm.DB
}

func NewDepartmentHierarchyRepository(ctx context.Context, dp *gorm.DB) *DepartmentHierarchyRepository {
	return &DepartmentHierarchyRepository{ctx: ctx, db: dp}
}

func (repo *DepartmentHierarchyRepository) Create(parentDepartmentID, childDepartmentID uint) (err error) {
	if err = gorm.G[entity.DepartmentHierarchy](repo.db).Create(repo.ctx, &entity.DepartmentHierarchy{
		ParentDepartmentID: parentDepartmentID,
		ChildDepartmentID:  childDepartmentID,
	}); err != nil {
		return fmt.Errorf("部署階層の作成に失敗しました: %w", err)
	}
	return nil
}

func (repo *DepartmentHierarchyRepository) Update(id uint, hierarchy entity.DepartmentHierarchy) (err error) {
	if _, err = gorm.G[entity.DepartmentHierarchy](repo.db).Where("id = ?", hierarchy.ID).Updates(repo.ctx, hierarchy); err != nil {
		return fmt.Errorf("部署階層の更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *DepartmentHierarchyRepository) Delete(id uint) (err error) {
	if _, err = gorm.G[entity.DepartmentHierarchy](repo.db).Where("id = ?", id).Delete(repo.ctx); err != nil {
		return fmt.Errorf("部署階層の削除に失敗しました: %w", err)
	}
	return nil
}

func (repo *DepartmentHierarchyRepository) Deletes(ids []uint) (err error) {
	if len(ids) == 0 {
		return nil
	}
	if _, err = gorm.G[entity.DepartmentHierarchy](repo.db).Where("id IN ?", ids).Delete(repo.ctx); err != nil {
		return fmt.Errorf("部署階層の削除に失敗しました: %w", err)
	}
	return nil
}

func (repo *DepartmentHierarchyRepository) GetAll() (ret0 []entity.DepartmentHierarchy, err error) {
	hierarchies, err := gorm.G[entity.DepartmentHierarchy](repo.db).Order("id ASC").
		Preload("ParentDepartment", nil).
		Preload("ChildDepartment", nil).Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("部署階層の全取得に失敗しました: %w", err)
	}
	return hierarchies, nil
}

func (repo *DepartmentHierarchyRepository) preloadWhere(query string, args ...any) ([]entity.DepartmentHierarchy, error) {
	hierarchies, err := gorm.G[entity.DepartmentHierarchy](repo.db).
		Where(query, args...).
		Order("id ASC").
		Preload("ParentDepartment", nil).
		Preload("ChildDepartment", nil).
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("部署階層情報の取得に失敗しました: %w", err)
	}
	return hierarchies, nil
}

func (repo *DepartmentHierarchyRepository) GetByParentDepartmentID(parentDepartmentID uint) (ret0 []entity.DepartmentHierarchy, err error) {
	hierarchies, err := repo.preloadWhere("parent_department_id = ?", parentDepartmentID)
	if err != nil {
		return nil, fmt.Errorf("親部署ID指定での部署階層取得に失敗しました: %w", err)
	}
	return hierarchies, nil
}

func (repo *DepartmentHierarchyRepository) GetByChildDepartmentID(childDepartmentID uint) (ret0 []entity.DepartmentHierarchy, err error) {
	hierarchies, err := repo.preloadWhere("child_department_id = ?", childDepartmentID)
	if err != nil {
		return nil, fmt.Errorf("子部署ID指定での部署階層取得に失敗しました: %w", err)
	}
	return hierarchies, nil
}

func (repo *DepartmentHierarchyRepository) GetByChildDepartmentIDs(childDepartmentIDs []uint) (ret0 []entity.DepartmentHierarchy, err error) {
	if len(childDepartmentIDs) == 0 {
		return []entity.DepartmentHierarchy{}, nil
	}
	hierarchies, err := repo.preloadWhere("child_department_id IN ?", childDepartmentIDs)
	if err != nil {
		return nil, fmt.Errorf("子部署ID指定での部署階層取得に失敗しました: %w", err)
	}
	return hierarchies, nil
}

func (repo *DepartmentHierarchyRepository) DeleteByParentDepartmentID(parentDepartmentID uint) (err error) {
	if _, err = gorm.G[entity.DepartmentHierarchy](repo.db).
		Where("parent_department_id = ?", parentDepartmentID).
		Delete(repo.ctx); err != nil {
		return fmt.Errorf("親部署ID指定での部署階層削除に失敗しました: %w", err)
	}
	return nil
}
