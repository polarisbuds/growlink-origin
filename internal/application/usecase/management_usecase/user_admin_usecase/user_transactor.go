package user_admin_usecase

import repository_interface "growlink/internal/domain/interface/repository"

func (uc *UserAdmin) inTx(fn func(*UserAdmin) error) error {
	return uc.tx.Do(func(r repository_interface.TxRepos) error {
		return fn(&UserAdmin{
			userRepo:       r.User,
			deptMemberRepo: r.DepartmentMember,
			teamMemberRepo: r.TeamMember,
			deptRepo:       r.Department,
			teamRepo:       r.Team,
			roleRepo:       r.Role,
		})
	})
}
