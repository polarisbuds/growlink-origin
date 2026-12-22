package repository_interface

type TxRepos struct {
	Department          DepartmentRepository
	Team                TeamRepository
	DepartmentHierarchy DepartmentHierarchyRepository
	DepartmentMember    DepartmentMemberRepository
	TeamMember          TeamMemberRepository
	User                UserRepository
	Role                RoleRepository
}

type Transactor interface {
	Do(fn func(TxRepos) error) error
}
