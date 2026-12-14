package repository_interface

import "growlink/internal/domain/entity"

//go:generate go tool mockgen -typed -source=$GOFILE -destination=mock/mock_$GOFILE -package=mock

type TeamMemberRepository interface {
	Create(teamID, memberID uint, isReader bool) error
	Update(teamMemberID uint, member *entity.TeamMember) error
	Delete(teamMemberID uint) error

	GetAll() ([]entity.TeamMember, error)
	GetByTeamID(teamID uint) ([]entity.TeamMember, error)
	GetByTeamIDs(teamIDs []uint) (map[uint][]entity.TeamMember, error)
	GetByMemberID(memberID uint) ([]entity.TeamMember, error)
	GetByMemberIDs(memberIDs []uint) (map[uint][]entity.TeamMember, error)
	GetByMemberIDsUnscoped(memberIDs []uint) (map[uint][]entity.TeamMember, error)
}
