package cache

import "growlink/internal/domain/entity"

func StripUserSecrets(users []entity.User) []entity.User {
	out := make([]entity.User, len(users))
	for idx := range users {
		out[idx] = stripUser(users[idx])
	}
	return out
}

func stripUser(user entity.User) entity.User {
	user.Password = nil
	user.ImageBase64 = nil
	if len(user.DepartmentMembers) > 0 {
		members := make([]entity.DepartmentMember, len(user.DepartmentMembers))
		for idx := range user.DepartmentMembers {
			members[idx] = user.DepartmentMembers[idx]
			if members[idx].User != nil {
				copied := stripUser(*members[idx].User)
				members[idx].User = &copied
			}
		}
		user.DepartmentMembers = members
	}
	if len(user.TeamMembers) > 0 {
		members := make([]entity.TeamMember, len(user.TeamMembers))
		for idx := range user.TeamMembers {
			members[idx] = user.TeamMembers[idx]
			if members[idx].Member != nil {
				copied := stripUser(*members[idx].Member)
				members[idx].Member = &copied
			}
		}
		user.TeamMembers = members
	}
	return user
}

func StripDepartmentSecrets(depts []entity.Department) []entity.Department {
	out := make([]entity.Department, len(depts))
	for idx := range depts {
		out[idx] = depts[idx]
		out[idx].DepartmentMembers = stripDepartmentMembers(depts[idx].DepartmentMembers)
		out[idx].Teams = stripTeams(depts[idx].Teams)
	}
	return out
}

func stripDepartmentMembers(members []entity.DepartmentMember) []entity.DepartmentMember {
	if len(members) == 0 {
		return members
	}
	out := make([]entity.DepartmentMember, len(members))
	for idx := range members {
		out[idx] = members[idx]
		if members[idx].User != nil {
			copied := stripUser(*members[idx].User)
			out[idx].User = &copied
		}
	}
	return out
}

func stripTeams(teams []entity.Team) []entity.Team {
	if len(teams) == 0 {
		return teams
	}
	out := make([]entity.Team, len(teams))
	for idx := range teams {
		out[idx] = teams[idx]
		out[idx].TeamMembers = stripTeamMembers(teams[idx].TeamMembers)
	}
	return out
}

func StripTeamMemberSecrets(members []entity.TeamMember) []entity.TeamMember {
	return stripTeamMembers(members)
}

func stripTeamMembers(members []entity.TeamMember) []entity.TeamMember {
	if len(members) == 0 {
		return members
	}
	out := make([]entity.TeamMember, len(members))
	for idx := range members {
		out[idx] = members[idx]
		if members[idx].Member != nil {
			copied := stripUser(*members[idx].Member)
			out[idx].Member = &copied
		}
	}
	return out
}

func StripTemplateSecrets(templates []entity.Template) []entity.Template {
	out := make([]entity.Template, len(templates))
	for idx := range templates {
		out[idx] = templates[idx]
		if templates[idx].User != nil {
			copied := stripUser(*templates[idx].User)
			out[idx].User = &copied
		}
	}
	return out
}
