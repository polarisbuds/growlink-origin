package infrastructure

import (
	"context"

	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/infrastructure/repository"

	"gorm.io/gorm"
)

type GormTransactor struct {
	ctx       context.Context
	db        *gorm.DB
	uploadDir string
}

func NewGormTransactor(ctx context.Context, db *gorm.DB, uploadDir string) *GormTransactor {
	return &GormTransactor{ctx: ctx, db: db, uploadDir: uploadDir}
}

func (t *GormTransactor) Do(fn func(repository_interface.TxRepos) error) error {
	return t.db.WithContext(t.ctx).Transaction(func(tx *gorm.DB) error {
		return fn(repository_interface.TxRepos{
			Department:          repository.NewDepartementRepository(t.ctx, tx),
			Team:                repository.NewTeamsRepository(t.ctx, tx),
			DepartmentHierarchy: repository.NewDepartmentHierarchyRepository(t.ctx, tx),
			DepartmentMember:    repository.NewDepartmentMemberRepository(t.ctx, tx),
			TeamMember:          repository.NewTeamMemberRepository(t.ctx, tx),
			User:                repository.NewUserRepository(t.ctx, tx, t.uploadDir),
			Role:                repository.NewRoleRepository(t.ctx, tx),
		})
	})
}
