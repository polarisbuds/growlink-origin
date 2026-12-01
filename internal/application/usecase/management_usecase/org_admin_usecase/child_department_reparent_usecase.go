package org_admin_usecase

import "growlink/internal/domain/entity"

func (uc *OrgAdmin) syncDepartmentAffiliationsForReparentedChildren(
	parentDeptID uint,
	childDeptIDs []uint,
) error {
	if len(childDeptIDs) == 0 {
		return nil
	}
	movedTeams, err := uc.moveChildDepartmentTeamsToParent(parentDeptID, childDeptIDs)
	if err != nil {
		return err
	}
	if len(movedTeams) > 0 {
		if err = uc.syncDepartmentAffiliationsForMovedTeams(parentDeptID, movedTeams); err != nil {
			return err
		}
	}
	return uc.syncRemainingMembersForReparentedChildren(parentDeptID, childDeptIDs)
}

func (uc *OrgAdmin) moveChildDepartmentTeamsToParent(
	parentDeptID uint,
	childDeptIDs []uint,
) ([]entity.Team, error) {
	childSet := departmentIDSet(childDeptIDs)
	allTeams, err := uc.teamRepo.GetAll()
	if err != nil {
		return nil, err
	}
	childTeams := filterTeamsByDepartmentIDs(allTeams, childSet)
	if len(childTeams) == 0 {
		return nil, nil
	}
	teamIDs := teamIDsFromTeams(childTeams)
	membersByTeamID, err := uc.teamMemberRepo.GetByTeamIDs(teamIDs)
	if err != nil {
		return nil, err
	}
	movedTeams := make([]entity.Team, len(childTeams))
	for i := range childTeams {
		movedTeams[i] = childTeams[i]
		movedTeams[i].TeamMembers = membersByTeamID[childTeams[i].ID]
		childTeams[i].DepartmentID = parentDeptID
		if err = uc.teamRepo.UpdateByID(&childTeams[i]); err != nil {
			return nil, err
		}
	}
	return movedTeams, nil
}

func departmentIDSet(ids []uint) map[uint]struct{} {
	out := make(map[uint]struct{}, len(ids))
	for i := range ids {
		out[ids[i]] = struct{}{}
	}
	return out
}

func filterTeamsByDepartmentIDs(
	teams []entity.Team,
	deptSet map[uint]struct{},
) []entity.Team {
	out := make([]entity.Team, 0)
	for i := range teams {
		if _, ok := deptSet[teams[i].DepartmentID]; ok {
			out = append(out, teams[i])
		}
	}
	return out
}

func teamIDsFromTeams(teams []entity.Team) []uint {
	ids := make([]uint, len(teams))
	for i := range teams {
		ids[i] = teams[i].ID
	}
	return ids
}

func (uc *OrgAdmin) syncRemainingMembersForReparentedChildren(
	parentDeptID uint,
	childDeptIDs []uint,
) error {
	childSet := departmentIDSet(childDeptIDs)
	deptMembersByDept, err := uc.deptMemberRepo.GetByDepartmentIDs(childDeptIDs)
	if err != nil {
		return err
	}
	userIDs := userIDsFromDepartmentMembersByDept(deptMembersByDept)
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
		oldDepts := oldChildDepartmentsForUser(userID, deptMembersByUser[userID], childSet)
		if len(oldDepts) == 0 {
			continue
		}
		removed, err := uc.syncOneUserAfterTeamDeptMove(
			userID, parentDeptID, oldDepts,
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

func userIDsFromDepartmentMembersByDept(
	byDept map[uint][]entity.DepartmentMember,
) []uint {
	seen := map[uint]struct{}{}
	ids := make([]uint, 0)
	for _, members := range byDept {
		for i := range members {
			uid := members[i].UserID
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

func oldChildDepartmentsForUser(
	userID uint,
	members []entity.DepartmentMember,
	childSet map[uint]struct{},
) map[uint]struct{} {
	out := map[uint]struct{}{}
	for i := range members {
		if members[i].UserID != userID {
			continue
		}
		if _, ok := childSet[members[i].DepartmentID]; ok {
			out[members[i].DepartmentID] = struct{}{}
		}
	}
	return out
}
