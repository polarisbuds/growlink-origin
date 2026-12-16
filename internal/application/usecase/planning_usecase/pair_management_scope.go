package planning_usecase

import (
	"context"
	"growlink/internal/domain/valueobject"
	logutils "growlink/internal/shared/logUtils"
	"log/slog"
)

// PairManagementScopeUserIDs returns user IDs whose pairings may be viewed or managed
// (department head/manager tree including child departments, team leader scope, and mentor mentees).
func (uc *PlanningAccessUsecase) PairManagementScopeUserIDs(userID uint, authority valueobject.Authority, systemRole valueobject.SystemRole) (ret0 map[uint]bool, err error) {
	const op = "planning_usecase.PairManagementScopeUserIDs"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
		slog.Int("authority", int(authority)),
		slog.Int("system_role", int(systemRole)),
	)
	defer func() {
		done(err)
	}()
	if systemRole == valueobject.SystemRoleAdmin || authority.IsOwner() {
		return nil, nil
	}
	visible := map[uint]bool{}

	deptUserIDs, err := uc.pairDepartmentScopeUserIDs(userID)
	if err != nil {
		return nil, err
	}
	for _, id := range deptUserIDs {
		if id > 0 {
			visible[id] = true
		}
	}

	teamIDs, err := uc.readerTeamIDs(userID)
	if err != nil {
		return nil, err
	}
	memberMapByTeamID, err := uc.teamMemberRepo.GetByTeamIDs(teamIDs)
	if err != nil {
		return nil, err
	}
	for _, members := range memberMapByTeamID {
		for _, member := range members {
			if member.MemberID > 0 {
				visible[member.MemberID] = true
			}
		}
	}

	if uc.pairingRepo != nil {
		mentorPairings, err := uc.pairingRepo.GetByMentorID(userID)
		if err != nil {
			return nil, err
		}
		for _, p := range mentorPairings {
			if p.MenteeID > 0 {
				visible[p.MenteeID] = true
			}
		}

		pairingsByMentee, err := uc.pairingRepo.GetByMenteeID(userID)
		if err != nil {
			return nil, err
		}
		if len(pairingsByMentee) > 0 {
			visible[userID] = true
		}
	}
	return visible, nil
}

func (uc *PlanningAccessUsecase) CanManagePairingMentee(userID uint, authority valueobject.Authority, systemRole valueobject.SystemRole, menteeID uint) (ret0 bool, err error) {
	const op = "planning_usecase.CanManagePairingMentee"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
		slog.Int("authority", int(authority)),
		slog.Int("system_role", int(systemRole)),
		slog.Uint64("mentee_user_id", uint64(menteeID)),
	)
	defer func() {
		done(err)
	}()
	if systemRole == valueobject.SystemRoleAdmin || authority.IsOwner() {
		return true, nil
	}
	scope, err := uc.PairManagementScopeUserIDs(userID, authority, systemRole)
	if err != nil {
		return false, err
	}
	return scope[menteeID], nil
}

func (uc *PlanningAccessUsecase) CanBreakPairing(userID uint, authority valueobject.Authority, systemRole valueobject.SystemRole, createdByUserID, menteeID uint) (ret0 bool, err error) {
	const op = "planning_usecase.CanBreakPairing"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
		slog.Int("authority", int(authority)),
		slog.Int("system_role", int(systemRole)),
		slog.Uint64("operator_user_id", uint64(createdByUserID)),
		slog.Uint64("mentee_user_id", uint64(menteeID)),
	)
	defer func() {
		done(err)
	}()
	if systemRole == valueobject.SystemRoleAdmin || authority.IsOwner() {
		return true, nil
	}
	if userID == createdByUserID && createdByUserID > 0 {
		return true, nil
	}
	return uc.CanManagePairingMentee(userID, authority, systemRole, menteeID)
}

func (uc *PlanningAccessUsecase) PairCreationScopeUserUUIDs(userID uint, authority valueobject.Authority, systemRole valueobject.SystemRole) (ret0 map[string]bool, err error) {
	const op = "planning_usecase.PairCreationScopeUserUUIDs"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
		slog.Int("authority", int(authority)),
		slog.Int("system_role", int(systemRole)),
	)
	defer func() {
		done(err)
	}()
	if systemRole == valueobject.SystemRoleAdmin || authority.IsOwner() {
		return nil, nil
	}
	eligible, err := uc.pairCreationEligible(userID, authority)
	if err != nil {
		return nil, err
	}
	if !eligible {
		return map[string]bool{}, nil
	}
	return uc.sameDepartmentScopeUserUUIDs(userID)
}

func (uc *PlanningAccessUsecase) pairCreationEligible(userID uint, authority valueobject.Authority) (ret0 bool, err error) {
	if authority.IsBoss() {
		return true, nil
	}
	if authority != valueobject.AuthorityGeneral {
		return false, nil
	}
	teamIDs, err := uc.readerTeamIDs(userID)
	if err != nil {
		return false, err
	}
	if len(teamIDs) > 0 {
		return true, nil
	}
	if uc.pairingRepo == nil {
		return false, nil
	}
	pairings, err := uc.pairingRepo.GetByMentorID(userID)
	if err != nil {
		return false, err
	}
	return len(pairings) > 0, nil
}

func (uc *PlanningAccessUsecase) sameDepartmentScopeUserUUIDs(userID uint) (ret0 map[string]bool, err error) {
	if uc.deptMemberRepo == nil {
		return map[string]bool{}, nil
	}
	memberships, err := uc.deptMemberRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	deptIDs := make([]uint, len(memberships))
	var deptIdx int
	for _, membership := range memberships {
		if membership.DepartmentID <= 0 {
			continue
		}
		deptIDs[deptIdx] = membership.DepartmentID
		deptIdx++
	}
	deptIDs = deptIDs[:deptIdx]
	if len(deptIDs) == 0 {
		return map[string]bool{}, nil
	}
	byDept, err := uc.deptMemberRepo.GetByDepartmentIDs(deptIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool)
	for _, members := range byDept {
		for _, member := range members {
			if member.User == nil || member.User.Suspended {
				continue
			}
			u := member.User.UUID.String()
			if u != "" {
				out[u] = true
			}
		}
	}
	return out, nil
}
