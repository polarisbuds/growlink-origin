package org_admin_usecase

import "growlink/internal/domain/entity"

type deptMembershipCleared struct {
	departmentID uint
	userID       uint
}

func (uc *OrgAdmin) syncDepartmentAffiliationsForMovedTeams(
	targetDeptID uint,
	movedTeams []entity.Team,
) error {
	userIDs := movedTeamMemberUserIDs(movedTeams)
	if len(userIDs) == 0 {
		return nil
	}
	deptMembersByUser, err := uc.deptMemberRepo.GetByUserIDs(userIDs)
	if err != nil {
		return err
	}
	teamMembersByUser, err := uc.teamMemberRepo.GetByMemberIDs(userIDs)
	if err != nil {
		return err
	}
	teamDeptByID, err := uc.teamDepartmentIDByMemberTeams(teamMembersByUser)
	if err != nil {
		return err
	}
	cleared := make([]deptMembershipCleared, 0)
	for _, userID := range userIDs {
		oldDepts := oldDepartmentsForUserOnMovedTeams(userID, movedTeams)
		removed, err := uc.syncOneUserAfterTeamDeptMove(
			userID, targetDeptID, oldDepts,
			deptMembersByUser[userID], teamMembersByUser[userID], teamDeptByID,
		)
		if err != nil {
			return err
		}
		for deptID := range removed {
			cleared = append(cleared, deptMembershipCleared{
				departmentID: deptID,
				userID:       userID,
			})
		}
	}
	return uc.clearDepartmentHeadsForRemovedMembers(cleared)
}

func movedTeamMemberUserIDs(movedTeams []entity.Team) []uint {
	seen := map[uint]struct{}{}
	ids := make([]uint, 0)
	for _, team := range movedTeams {
		for i := range team.TeamMembers {
			uid := team.TeamMembers[i].MemberID
			if uid == 0 {
				continue
			}
			if _, ok := seen[uid]; ok {
				continue
			}
			seen[uid] = struct{}{}
			ids = append(ids, uid)
		}
	}
	return ids
}

func oldDepartmentsForUserOnMovedTeams(userID uint, movedTeams []entity.Team) map[uint]struct{} {
	out := map[uint]struct{}{}
	for _, team := range movedTeams {
		for i := range team.TeamMembers {
			if team.TeamMembers[i].MemberID != userID {
				continue
			}
			out[team.DepartmentID] = struct{}{}
		}
	}
	return out
}

func userBelongsToDepartmentViaTeam(
	teamMemberships []entity.TeamMember,
	teamDeptByID map[uint]uint,
	deptID uint,
) bool {
	for i := range teamMemberships {
		if teamDeptByID[teamMemberships[i].TeamID] == deptID {
			return true
		}
	}
	return false
}

func (uc *OrgAdmin) teamDepartmentIDByMemberTeams(
	teamMembersByUser map[uint][]entity.TeamMember,
) (map[uint]uint, error) {
	teamIDSet := map[uint]struct{}{}
	for _, rows := range teamMembersByUser {
		for i := range rows {
			teamIDSet[rows[i].TeamID] = struct{}{}
		}
	}
	if len(teamIDSet) == 0 {
		return map[uint]uint{}, nil
	}
	teamIDs := make([]uint, 0, len(teamIDSet))
	for tid := range teamIDSet {
		teamIDs = append(teamIDs, tid)
	}
	teams, err := uc.teamRepo.GetByIDs(teamIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[uint]uint, len(teams))
	for i := range teams {
		out[teams[i].ID] = teams[i].DepartmentID
	}
	return out, nil
}

func (uc *OrgAdmin) syncOneUserAfterTeamDeptMove(
	userID, targetDeptID uint,
	oldDepts map[uint]struct{},
	current []entity.DepartmentMember,
	teamMemberships []entity.TeamMember,
	teamDeptByID map[uint]uint,
) (clearedOldDepts map[uint]struct{}, err error) {
	want := departmentRoleWantFromMembers(current)
	clearedOldDepts = map[uint]struct{}{}
	for oldDept := range oldDepts {
		if userBelongsToDepartmentViaTeam(teamMemberships, teamDeptByID, oldDept) {
			continue
		}
		roleFromOld := want[oldDept]
		delete(want, oldDept)
		clearedOldDepts[oldDept] = struct{}{}
		if _, has := want[targetDeptID]; has {
			continue
		}
		roleID := roleFromOld
		if roleID == 0 {
			roleID = firstRoleIDFromMembers(current)
		}
		if roleID == 0 {
			roleID, err = uc.resolveRoleIDForUser(userID)
			if err != nil {
				return nil, err
			}
		}
		want[targetDeptID] = roleID
	}
	syncRows := make([]entity.DepartmentMember, 0, len(want))
	for deptID, roleID := range want {
		syncRows = append(syncRows, entity.DepartmentMember{
			DepartmentID: deptID,
			UserID:       userID,
			RoleID:       roleID,
		})
	}
	if err = uc.deptMemberRepo.SyncUserDepartments(userID, syncRows); err != nil {
		return nil, err
	}
	return clearedOldDepts, nil
}

func departmentRoleWantFromMembers(members []entity.DepartmentMember) map[uint]uint {
	want := map[uint]uint{}
	for i := range members {
		want[members[i].DepartmentID] = members[i].RoleID
	}
	return want
}

func firstRoleIDFromMembers(members []entity.DepartmentMember) uint {
	for i := range members {
		if members[i].RoleID != 0 {
			return members[i].RoleID
		}
	}
	return 0
}

func (uc *OrgAdmin) clearDepartmentHeadsForRemovedMembers(cleared []deptMembershipCleared) error {
	if len(cleared) == 0 {
		return nil
	}
	deptIDSet := map[uint]struct{}{}
	for i := range cleared {
		deptIDSet[cleared[i].departmentID] = struct{}{}
	}
	deptIDs := make([]uint, 0, len(deptIDSet))
	for id := range deptIDSet {
		deptIDs = append(deptIDs, id)
	}
	depts, err := uc.deptRepo.GetByIDs(deptIDs)
	if err != nil {
		return err
	}
	headByDept := map[uint]uint{}
	for i := range depts {
		headByDept[depts[i].ID] = depts[i].HeadUserID
	}
	clearedHeadDepts := map[uint]struct{}{}
	for i := range cleared {
		row := cleared[i]
		if headByDept[row.departmentID] != row.userID {
			continue
		}
		clearedHeadDepts[row.departmentID] = struct{}{}
	}
	for deptID := range clearedHeadDepts {
		if err = uc.deptRepo.UpdateHeadUserID(deptID, 0); err != nil {
			return err
		}
	}
	return nil
}
