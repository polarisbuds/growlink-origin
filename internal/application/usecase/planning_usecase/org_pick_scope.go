package planning_usecase

import (
	outputmodel "growlink/internal/application/model/output_model"
	"growlink/internal/domain/valueobject"
)

func filterDepartmentOutputs(
	depts []outputmodel.DepartmentOutput,
	allowed map[uint]bool,
) []outputmodel.DepartmentOutput {
	if allowed == nil {
		out := make([]outputmodel.DepartmentOutput, len(depts))
		copy(out, depts)
		return out
	}
	out := make([]outputmodel.DepartmentOutput, 0, len(allowed))
	for _, d := range depts {
		if allowed[d.ID] {
			out = append(out, d)
		}
	}
	return out
}

func departmentUUIDAllowSet(
	depts []outputmodel.DepartmentOutput,
	allowed map[uint]bool,
) map[string]bool {
	if allowed == nil {
		return nil
	}
	out := make(map[string]bool, len(allowed))
	for _, d := range depts {
		if allowed[d.ID] {
			out[d.UUID] = true
		}
	}
	return out
}

func filterTeamOutputs(
	teams []PlanningDirectoryTeam,
	deptUUIDAllow map[string]bool,
) []PlanningDirectoryTeam {
	if deptUUIDAllow == nil {
		out := make([]PlanningDirectoryTeam, len(teams))
		copy(out, teams)
		return out
	}
	out := make([]PlanningDirectoryTeam, 0, len(teams))
	for _, t := range teams {
		if deptUUIDAllow[t.DepartmentUuid] {
			out = append(out, t)
		}
	}
	return out
}

func (uc *PlanningAccessUsecase) orgPickDepartmentIDs(userID uint) (map[uint]bool, bool, error) {
	if uc.deptMemberRepo == nil || uc.hierarchyRepo == nil || userID == 0 {
		return nil, false, nil
	}

	memberships, err := uc.deptMemberRepo.GetByUserID(userID)
	if err != nil {
		return nil, false, err
	}

	hierarchies, err := uc.hierarchyRepo.GetAll()
	if err != nil {
		return nil, false, err
	}

	headRoots, managerRoots := departmentRoleRoots(memberships)
	roots := make([]uint, 0, len(headRoots)+len(managerRoots))
	roots = append(roots, headRoots...)
	roots = append(roots, managerRoots...)
	if len(roots) == 0 {
		return nil, false, nil
	}
	ids := descendantDepartmentIDs(roots, hierarchies)
	set := make(map[uint]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set, true, nil
}

func (uc *PlanningAccessUsecase) ApplyOrgPickToDirectory(
	out *PlanningDirectoryResponse,
	viewerUserID uint,
	systemRole valueobject.SystemRole,
) error {
	if out == nil {
		return nil
	}
	if fullPlanningAccess(systemRole) {
		out.CanOrgPick = true
		out.OrgPickDepartments = filterDepartmentOutputs(out.Departments, nil)
		out.OrgPickTeams = filterTeamOutputs(out.Teams, nil)
		return nil
	}
	allowed, canPick, err := uc.orgPickDepartmentIDs(viewerUserID)
	if err != nil {
		return err
	}
	out.CanOrgPick = canPick
	if !canPick {
		out.OrgPickDepartments = nil
		out.OrgPickTeams = nil
		return nil
	}
	out.OrgPickDepartments = filterDepartmentOutputs(out.Departments, allowed)
	uuidAllow := departmentUUIDAllowSet(out.Departments, allowed)
	out.OrgPickTeams = filterTeamOutputs(out.Teams, uuidAllow)
	return nil
}
