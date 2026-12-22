package org_admin_usecase

import repository_interface "growlink/internal/domain/interface/repository"

func (uc *OrgAdmin) inTx(fn func(*OrgAdmin) error) error {
	return uc.tx.Do(func(r repository_interface.TxRepos) error {
		return fn(&OrgAdmin{
			deptRepo:       r.Department,
			teamRepo:       r.Team,
			hierarchyRepo:  r.DepartmentHierarchy,
			deptMemberRepo: r.DepartmentMember,
			teamMemberRepo: r.TeamMember,
			userRepo:       r.User,
		})
	})
}
