package infrastructure

import (
	"context"

	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/infrastructure/repository"
	"growlink/internal/infrastructure/repository/cache"

	"gorm.io/gorm"
)

type GormTransactor struct {
	ctx       context.Context
	db        *gorm.DB
	uploadDir string
	cache     *cache.MasterCache
}

func NewGormTransactor(ctx context.Context, db *gorm.DB, uploadDir string) *GormTransactor {
	return &GormTransactor{ctx: ctx, db: db, uploadDir: uploadDir}
}

func (t *GormTransactor) WithCache(master *cache.MasterCache) *GormTransactor {
	t.cache = master
	return t
}

func (t *GormTransactor) Do(fn func(repository_interface.TxRepos) error) error {
	dirty := cache.NewTxDirty()
	err := t.db.WithContext(t.ctx).Transaction(func(tx *gorm.DB) error {
		return fn(t.txRepos(tx, dirty))
	})
	if err != nil {
		return err
	}
	if t.cache != nil {
		_ = t.cache.FlushDirty(dirty)
	}
	return nil
}

func (t *GormTransactor) txRepos(tx *gorm.DB, dirty *cache.TxDirty) repository_interface.TxRepos {
	dept := repository.NewDepartementRepository(t.ctx, tx)
	team := repository.NewTeamsRepository(t.ctx, tx)
	hierarchy := repository.NewDepartmentHierarchyRepository(t.ctx, tx)
	deptMember := repository.NewDepartmentMemberRepository(t.ctx, tx)
	teamMember := repository.NewTeamMemberRepository(t.ctx, tx)
	user := repository.NewUserRepository(t.ctx, tx, t.uploadDir)
	role := repository.NewRoleRepository(t.ctx, tx)
	if t.cache == nil {
		return repository_interface.TxRepos{
			Department: dept, Team: team, DepartmentHierarchy: hierarchy,
			DepartmentMember: deptMember, TeamMember: teamMember, User: user, Role: role,
		}
	}
	return repository_interface.TxRepos{
		Department:          cache.NewCachedDepartmentRepository(dept, t.cache, true).BindDirty(dirty),
		Team:                cache.NewCachedTeamRepository(team, t.cache, true).BindDirty(dirty),
		DepartmentHierarchy: cache.NewCachedDepartmentHierarchyRepository(hierarchy, t.cache, true).BindDirty(dirty),
		DepartmentMember:    cache.NewCachedDepartmentMemberRepository(deptMember, t.cache, true).BindDirty(dirty),
		TeamMember:          cache.NewCachedTeamMemberRepository(teamMember, t.cache, true).BindDirty(dirty),
		User:                cache.NewCachedUserRepository(user, t.cache, true).BindDirty(dirty),
		Role:                cache.NewCachedRoleRepository(role, t.cache, true).BindDirty(dirty),
	}
}
