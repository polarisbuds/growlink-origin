package org_admin_usecase

import (
	"context"
	"fmt"
	outputmodel "growlink/internal/application/model/output_model"
	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"
	logutils "growlink/internal/shared/logUtils"
	"log/slog"
	"slices"
	"strings"
	"sync"

	"golang.org/x/sync/errgroup"
)

type OrgAdmin struct {
	deptRepo       repository_interface.DepartmentRepository
	teamRepo       repository_interface.TeamRepository
	hierarchyRepo  repository_interface.DepartmentHierarchyRepository
	deptMemberRepo repository_interface.DepartmentMemberRepository
	teamMemberRepo repository_interface.TeamMemberRepository
	userRepo       repository_interface.UserRepository
	tx             repository_interface.Transactor
}

func NewOrgAdmin(
	deptRepo repository_interface.DepartmentRepository,
	teamRepo repository_interface.TeamRepository,
	hierarchyRepo repository_interface.DepartmentHierarchyRepository,
	deptMemberRepo repository_interface.DepartmentMemberRepository,
	teamMemberRepo repository_interface.TeamMemberRepository,
	userRepo repository_interface.UserRepository,
	tx repository_interface.Transactor,
) *OrgAdmin {
	return &OrgAdmin{
		deptRepo:       deptRepo,
		teamRepo:       teamRepo,
		hierarchyRepo:  hierarchyRepo,
		deptMemberRepo: deptMemberRepo,
		teamMemberRepo: teamMemberRepo,
		userRepo:       userRepo,
		tx:             tx,
	}
}

func (uc *OrgAdmin) ListTree() (ret0 []outputmodel.OrgTreeNodeOutput, err error) {
	const op = "org_admin_usecase.ListTree"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op)
	defer func() {
		done(err)
	}()

	group, _ := errgroup.WithContext(context.Background())

	var (
		depts           []entity.Department
		teams           []entity.Team
		hierarchies     []entity.DepartmentHierarchy
		membersByDeptID []entity.TeamMember
	)

	deptByID := map[uint]entity.Department{}
	deptIDs := []uint{}
	userByID := map[uint]entity.User{}
	usersByDept := map[uint][]uint{}
	headRoleByUserDept := map[uint]map[uint]string{}
	membersByDeptIDMap := map[uint][]entity.DepartmentMember{}
	group.Go(func() error {
		var err error
		depts, err = uc.deptRepo.GetAll()
		if err != nil {
			return err
		}

		for _, dept := range depts {
			deptByID[dept.ID] = dept
			deptIDs = append(deptIDs, dept.ID)
		}

		membersByDeptIDMap, err = uc.deptMemberRepo.GetByDepartmentIDs(deptIDs)
		if err != nil {
			return err
		}

		for _, deptID := range deptIDs {
			members, ok := membersByDeptIDMap[deptID]
			if !ok {
				continue
			}

			for _, member := range members {
				usersByDept[deptID] = append(usersByDept[deptID], member.UserID)
				if member.User != nil {
					userByID[member.UserID] = *member.User
				}
				if member.Role == nil {
					continue
				}
				if headRoleByUserDept[member.DepartmentID] == nil {
					headRoleByUserDept[member.DepartmentID] = map[uint]string{}
				}
				headRoleByUserDept[member.DepartmentID][member.UserID] = member.Role.Name
			}
		}
		return nil
	})

	childMap := map[uint][]uint{}
	childSet := map[uint]bool{}
	group.Go(func() error {
		var err error
		hierarchies, err = uc.hierarchyRepo.GetAll()
		if err != nil {
			return err
		}

		for _, h := range hierarchies {
			childMap[h.ParentDepartmentID] = append(childMap[h.ParentDepartmentID], h.ChildDepartmentID)
			childSet[h.ChildDepartmentID] = true
		}
		return nil
	})

	teamsByDept := map[uint][]entity.Team{}
	group.Go(func() error {
		var err error
		teams, err = uc.teamRepo.GetAll()
		if err != nil {
			return err
		}
		for _, t := range teams {
			teamsByDept[t.DepartmentID] = append(teamsByDept[t.DepartmentID], t)
		}
		return nil
	})

	leaderByTeam := map[uint]string{}
	leaderRoleByTeam := map[uint]string{}
	membersByTeam := map[uint][]uint{}
	group.Go(func() error {
		var err error
		membersByDeptID, err = uc.teamMemberRepo.GetAll()
		if err != nil {
			return err
		}
		for _, m := range membersByDeptID {
			membersByTeam[m.TeamID] = append(membersByTeam[m.TeamID], m.MemberID)
			if m.IsReader && m.Member != nil {
				leaderByTeam[m.TeamID] = m.Member.Name
				if m.Team != nil {
					if roleName := memberRoleNameForDepartment(m.Member.DepartmentMembers, m.Team.DepartmentID); roleName != "" {
						leaderRoleByTeam[m.TeamID] = roleName
					}
				}
			}
		}
		return nil
	})

	if err = group.Wait(); err != nil {
		return nil, fmt.Errorf("部署階層取得処理に失敗しました: %w", err)
	}

	parentByChild := map[uint]uint{}
	for _, h := range hierarchies {
		parentByChild[h.ChildDepartmentID] = h.ParentDepartmentID
	}
	for parentID := range childMap {
		ids := childMap[parentID]
		slices.SortFunc(ids, func(a, b uint) int {
			return compareDepartmentByOrder(deptByID[a], deptByID[b])
		})
		childMap[parentID] = ids
	}
	for deptID := range teamsByDept {
		sortTeamsByOrder(teamsByDept[deptID])
	}

	memberCountByDept := map[uint]int{}
	for _, deptID := range deptIDs {
		seen := map[uint]bool{}
		for _, subID := range subtreeDeptIDs(childMap, deptID) {
			for _, uid := range usersByDept[subID] {
				seen[uid] = true
			}
			for _, team := range teamsByDept[subID] {
				for _, uid := range membersByTeam[team.ID] {
					seen[uid] = true
				}
			}
		}
		memberCountByDept[deptID] = len(seen)
	}

	var nodes []outputmodel.OrgTreeNodeOutput
	var walk func(deptID uint, depth int, isRoot bool)
	walk = func(deptID uint, depth int, isRoot bool) {
		d := deptByID[deptID]
		headName, headRole := "", ""
		if d.HeadUserID != 0 {
			if u, ok := userByID[d.HeadUserID]; ok {
				headName = u.Name
			}
			if roles, ok := headRoleByUserDept[d.ID]; ok {
				headRole = roles[d.HeadUserID]
			}
		}
		parentUUID := ""
		if parentID, ok := parentByChild[deptID]; ok {
			if p, exists := deptByID[parentID]; exists {
				parentUUID = p.UUID.String()
			}
		}
		nodes = append(nodes, outputmodel.OrgTreeNodeOutput{
			Kind:            "department",
			UUID:            d.UUID.String(),
			Name:            d.Name,
			Depth:           depth,
			IsRoot:          isRoot,
			ParentUUID:      parentUUID,
			MemberCount:     memberCountByDept[d.ID],
			HeadUserName:    headName,
			HeadUserRole:    headRole,
			DepartmentCount: len(childMap[d.ID]),
			TeamCount:       len(teamsByDept[d.ID]),
		})
		if teams, exists := teamsByDept[d.ID]; exists {
			deptUUID := d.UUID.String()
			for _, team := range teams {
				nodes = append(nodes, outputmodel.OrgTreeNodeOutput{
					Kind:            "team",
					UUID:            team.UUID.String(),
					Name:            team.Name,
					Depth:           depth + 1,
					ParentUUID:      deptUUID,
					LeaderName:      leaderByTeam[team.ID],
					LeaderRole:      leaderRoleByTeam[team.ID],
					TeamMemberCount: len(membersByTeam[team.ID]),
				})
			}
		}
		for _, childID := range childMap[deptID] {
			walk(childID, depth+1, false)
		}
	}

	roots := make([]entity.Department, 0, len(depts))
	for _, d := range depts {
		if !childSet[d.ID] {
			roots = append(roots, d)
		}
	}
	sortDepartmentsByOrder(roots)
	for i := range roots {
		walk(roots[i].ID, 0, true)
	}
	return nodes, nil
}

func subtreeDeptIDs(childMap map[uint][]uint, deptID uint) []uint {
	ids := []uint{deptID}
	for _, childID := range childMap[deptID] {
		ids = append(ids, subtreeDeptIDs(childMap, childID)...)
	}
	return ids
}

func (uc *OrgAdmin) GetDepartmentDetail(id uint) (ret0 *outputmodel.OrgDetailOutput, err error) {
	const op = "org_admin_usecase.GetDepartmentDetail"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("department_id", uint64(id)),
	)
	defer func() {
		done(err)
	}()

	deptMembers, err := uc.deptMemberRepo.GetByDepartmentID(id)
	if err != nil {
		return nil, err
	}

	members := make([]outputmodel.OrgMemberOutput, len(deptMembers))
	userUUIDs := make([]string, len(deptMembers))
	managerUUIDs := make([]string, 0)
	wg := sync.WaitGroup{}
	wg.Go(func() {
		for idx, row := range deptMembers {
			name := ""
			suspended := false
			userUUID := ""
			if row.User != nil {
				name = row.User.Name
				suspended = row.User.Suspended
				userUUID = row.User.UUID.String()
			}
			title := "メンバー"
			if row.Role != nil && row.Role.Name != "" {
				title = row.Role.Name
			}

			userUUIDs[idx] = userUUID
			members[idx] = outputmodel.OrgMemberOutput{
				UserUUID:  userUUID,
				UserName:  name,
				Title:     title,
				Suspended: suspended,
			}
			if row.IsManager && !row.IsHead {
				managerUUIDs = append(managerUUIDs, userUUID)
			}
		}
	})

	var (
		dept       *entity.Department
		isRoot     bool
		childUUIDs []string
	)
	group, _ := errgroup.WithContext(context.Background())
	group.Go(func() error {
		var err error
		dept, err = uc.deptRepo.GetByID(id)
		if err != nil {
			return err
		}

		var childIDs []uint
		isRoot, childIDs, err = uc.departmentMeta(id)
		if err != nil {
			return err
		}

		if childUUIDs, err = uc.departmentUUIDByIDs(childIDs...); err != nil {
			return err
		}
		return nil
	})

	teams, err := uc.teamRepo.GetByDepartmentID(id)
	if err != nil {
		return nil, err
	}
	teamUUIDs := make([]string, len(teams))
	for idx, t := range teams {
		teamUUIDs[idx] = t.UUID.String()
	}

	wg.Wait()
	if err := group.Wait(); err != nil {
		return nil, err
	}

	var headUserUUID string
	if dept.HeadUserID != 0 {
		var err error
		if headUserUUID, err = uc.userUUIDByID(dept.HeadUserID); err != nil {
			return nil, err
		}
	}
	return &outputmodel.OrgDetailOutput{
		Kind:                 "department",
		UUID:                 dept.UUID.String(),
		Name:                 dept.Name,
		IsRoot:               isRoot,
		DepartmentUUID:       dept.UUID.String(),
		Members:              members,
		ChildDepartmentUUIDs: childUUIDs,
		TeamUUIDs:            teamUUIDs,
		UserUUIDs:            userUUIDs,
		HeadUserUUID:         headUserUUID,
		ManagerUserUUIDs:     managerUUIDs,
	}, nil
}

func departmentIsAncestor(ancestorID, deptID uint, parentOf map[uint]uint) bool {
	seen := map[uint]bool{}
	for cur := deptID; cur != 0; {
		if seen[cur] {
			break
		}
		seen[cur] = true
		parentID, ok := parentOf[cur]
		if !ok {
			break
		}
		if parentID == ancestorID {
			return true
		}
		cur = parentID
	}
	return false
}

func (uc *OrgAdmin) departmentMeta(id uint) (isRoot bool, childIDs []uint, err error) {
	parentHierarchies, err := uc.hierarchyRepo.GetByChildDepartmentID(id)
	if err != nil {
		return false, nil, err
	}
	if len(parentHierarchies) == 0 {
		isRoot = true
	}

	hierarchies, err := uc.hierarchyRepo.GetByParentDepartmentID(id)
	if err != nil {
		return false, nil, err
	}
	childIDs = make([]uint, len(hierarchies))
	for idx, h := range hierarchies {
		childIDs[idx] = h.ChildDepartmentID
	}
	return isRoot, childIDs, nil
}

func (uc *OrgAdmin) GetTeamDetail(id uint) (ret0 *outputmodel.OrgDetailOutput, err error) {
	const op = "org_admin_usecase.GetTeamDetail"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("team_id", uint64(id)),
	)
	defer func() {
		done(err)
	}()

	wg := sync.WaitGroup{}
	members, err := uc.teamMemberRepo.GetByTeamID(id)
	if err != nil {
		return nil, err
	}
	memberIDs := make([]uint, len(members))
	outMembers := make([]outputmodel.OrgMemberOutput, len(members))

	var leaderID uint
	wg.Go(func() {
		for idx, m := range members {
			name := ""
			suspended := false
			userUUID := ""
			if m.Member != nil {
				name = m.Member.Name
				suspended = m.Member.Suspended
				userUUID = m.Member.UUID.String()
			}
			title := "メンバー"
			if m.IsReader {
				title = "SM"
				leaderID = m.MemberID
			}

			memberIDs[idx] = m.MemberID
			outMembers[idx] = outputmodel.OrgMemberOutput{
				UserUUID:  userUUID,
				UserName:  name,
				Title:     title,
				Suspended: suspended,
			}
		}
	})

	team, err := uc.teamRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	wg.Wait()
	memberUUIDs, err := uc.userUUIDByIDs(memberIDs...)
	if err != nil {
		return nil, fmt.Errorf("メンバーのIDからUUIDへの変換に失敗しました: %w", err)
	}
	var leaderUUID string
	if leaderID != 0 {
		if leaderUUID, err = uc.userUUIDByID(leaderID); err != nil {
			return nil, fmt.Errorf("リーダーのIDからUUIDへの変換に失敗しました: %w", err)
		}
	}
	departmentUUID, err := uc.departmentUUIDByID(team.DepartmentID)
	if err != nil {
		return nil, fmt.Errorf("部署のIDからUUIDへの変換に失敗しました: %w", err)
	}

	return &outputmodel.OrgDetailOutput{
		Kind:           "team",
		UUID:           team.UUID.String(),
		Name:           team.Name,
		DepartmentUUID: departmentUUID,
		Members:        outMembers,
		MemberUUIDs:    memberUUIDs,
		LeaderUUID:     leaderUUID,
	}, nil
}

type UpdateDepartmentInput struct {
	Name                 string   `json:"name"`
	ChildDepartmentUUIDs []string `json:"childDepartmentUuids"`
	TeamUUIDs            []string `json:"teamUuids"`
	UserUUIDs            []string `json:"userUuids"`
	HeadUserUUID         string   `json:"headUserUuid"`
	ManagerUserUUIDs     []string `json:"managerUserUuids"`
}

func (uc *OrgAdmin) UpdateDepartment(id uint, input UpdateDepartmentInput) (err error) {
	const op = "org_admin_usecase.UpdateDepartment"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("department_id", uint64(id)),
		slog.String("head_user_uuid", input.HeadUserUUID),
		slog.Any("manager_user_uuids", input.ManagerUserUUIDs),
		slog.Any("user_uuids", input.UserUUIDs),
		slog.Any("child_department_uuids", input.ChildDepartmentUUIDs),
	)
	defer func() {
		done(err)
	}()
	dept, err := uc.deptRepo.GetByID(id)
	if err != nil {
		return err
	}
	childDepartmentIDs, err := uc.resolveDepartmentUUIDs(input.ChildDepartmentUUIDs)
	if err != nil {
		return err
	}
	teams, err := uc.teamRepo.GetByUUIDs(input.TeamUUIDs)
	if err != nil {
		return err
	}
	userIDs, err := uc.resolveUserUUIDs(input.UserUUIDs)
	if err != nil {
		return err
	}
	headUserID, err := uc.resolveUserUUIDOptional(input.HeadUserUUID)
	if err != nil {
		return err
	}
	managerUserIDs, err := uc.resolveUserUUIDs(input.ManagerUserUUIDs)
	if err != nil {
		return err
	}
	if err = uc.validateDepartmentLeaderCandidate(headUserID); err != nil {
		return err
	}
	if err = uc.validateDepartmentLeadersCandidate(managerUserIDs); err != nil {
		return err
	}
	return uc.inTx(func(txUC *OrgAdmin) error {
		if input.Name != "" {
			dept.Name = input.Name
			if err = txUC.deptRepo.UpdateByID(dept); err != nil {
				return err
			}
		}

		if userIDs != nil {
			if err = txUC.syncDepartmentMemberFlags(id, userIDs, headUserID, managerUserIDs); err != nil {
				return err
			}
		} else if err = txUC.applyDepartmentHeadOnly(id, headUserID, managerUserIDs); err != nil {
			return err
		}

		movedTeams := make([]entity.Team, 0, len(teams))
		var err error
		for i := range teams {
			team := teams[i]
			if team.DepartmentID != id {
				movedTeams = append(movedTeams, team)
			}
			team.DepartmentID = id
			if err = txUC.teamRepo.UpdateByID(&team); err != nil {
				return err
			}
		}
		if len(movedTeams) > 0 {
			if err = txUC.syncDepartmentAffiliationsForMovedTeams(id, movedTeams); err != nil {
				return err
			}
		}

		reparentedChildIDs := make([]uint, 0)
		if childDepartmentIDs != nil {
			reparentedChildIDs, err = txUC.syncChildDepartments(id, childDepartmentIDs)
			if err != nil {
				return err
			}
		}
		if len(reparentedChildIDs) > 0 {
			return txUC.syncDepartmentAffiliationsForReparentedChildren(id, reparentedChildIDs)
		}
		return nil
	})
}

// syncChildDepartments は id の子部署を wantChildIDs に差分更新し、新たに付いた子部署IDを返す。
func (uc *OrgAdmin) syncChildDepartments(id uint, wantChildIDs []uint) ([]uint, error) {
	want, err := uc.validateChildDepartments(id, wantChildIDs)
	if err != nil {
		return nil, err
	}
	existing, err := uc.hierarchyRepo.GetByParentDepartmentID(id)
	if err != nil {
		return nil, err
	}
	have := make(map[uint]struct{}, len(existing))
	removeHierarchyIDs := make([]uint, 0, len(existing))
	for _, row := range existing {
		have[row.ChildDepartmentID] = struct{}{}
		if _, keep := want[row.ChildDepartmentID]; !keep {
			removeHierarchyIDs = append(removeHierarchyIDs, row.ID)
		}
	}
	if err = uc.hierarchyRepo.Deletes(removeHierarchyIDs); err != nil {
		return nil, err
	}

	addChildIDs := make([]uint, 0, len(want))
	for _, childID := range wantChildIDs {
		if _, ok := have[childID]; ok {
			continue
		}
		have[childID] = struct{}{}
		addChildIDs = append(addChildIDs, childID)
	}
	if err = uc.detachCurrentParents(addChildIDs); err != nil {
		return nil, err
	}
	for _, childID := range addChildIDs {
		if err = uc.hierarchyRepo.Create(id, childID); err != nil {
			return nil, err
		}
	}
	return addChildIDs, nil
}

// validateChildDepartments は自己参照・循環を検証し、重複排除した子部署の集合を返す。
func (uc *OrgAdmin) validateChildDepartments(id uint, childIDs []uint) (map[uint]struct{}, error) {
	hierarchies, err := uc.hierarchyRepo.GetAll()
	if err != nil {
		return nil, err
	}
	parentOf := make(map[uint]uint, len(hierarchies))
	for _, h := range hierarchies {
		parentOf[h.ChildDepartmentID] = h.ParentDepartmentID
	}
	want := make(map[uint]struct{}, len(childIDs))
	for _, childID := range childIDs {
		if childID == id {
			return nil, fmt.Errorf("自分自身を子部署に指定できません")
		}
		if departmentIsAncestor(childID, id, parentOf) {
			return nil, fmt.Errorf("循環する子部署は指定できません")
		}
		want[childID] = struct{}{}
	}
	return want, nil
}

// detachCurrentParents は childIDs が現在持っている親子リンクをまとめて外す。
func (uc *OrgAdmin) detachCurrentParents(childIDs []uint) error {
	if len(childIDs) == 0 {
		return nil
	}
	parents, err := uc.hierarchyRepo.GetByChildDepartmentIDs(childIDs)
	if err != nil {
		return err
	}
	parentHierarchyIDs := make([]uint, len(parents))
	for idx, p := range parents {
		parentHierarchyIDs[idx] = p.ID
	}
	return uc.hierarchyRepo.Deletes(parentHierarchyIDs)
}

func (uc *OrgAdmin) validateDepartmentLeaderCandidate(userID uint) error {
	if userID == 0 {
		return nil
	}
	user, err := uc.userRepo.GetByID(userID)
	if err != nil {
		return fmt.Errorf("ユーザが見つかりません")
	}
	if int(user.Authority) >= int(valueobject.AuthorityBoss) {
		return nil
	}
	return fmt.Errorf("責任者・管理職にはボス以上のユーザーを指定してください")
}

func (uc *OrgAdmin) validateDepartmentLeadersCandidate(userIDs []uint) error {
	if userIDs == nil {
		return nil
	}
	users, err := uc.userRepo.GetByIDs(userIDs)
	if err != nil {
		return fmt.Errorf("ユーザが見つかりません")
	}
	for _, user := range users {
		if int(user.Authority) < int(valueobject.AuthorityBoss) {
			return fmt.Errorf("責任者・管理職にはボス以上のユーザーを指定してください")
		}
	}
	return nil
}

func departmentMemberIsManager(
	userID, headUserID uint,
	managerUserIDs []uint,
	explicitManagers map[uint]bool,
	prevManager, prevHead map[uint]bool,
) bool {
	if headUserID != 0 && userID == headUserID {
		return true
	}
	if managerUserIDs == nil {
		return prevManager[userID] && !prevHead[userID]
	}
	return explicitManagers[userID]
}

func (uc *OrgAdmin) applyDepartmentHeadOnly(departmentID uint, headUserID uint, managerUserIDs []uint) error {
	existing, err := uc.deptMemberRepo.GetByDepartmentID(departmentID)
	if err != nil {
		return err
	}
	return uc.replaceDepartmentMemberFlags(departmentID, headUserID, managerUserIDs, existing, nil)
}

func (uc *OrgAdmin) syncDepartmentMemberFlags(departmentID uint, userIDs []uint, headUserID uint, managerUserIDs []uint) error {
	existing, err := uc.deptMemberRepo.GetByDepartmentID(departmentID)
	if err != nil {
		return err
	}
	return uc.replaceDepartmentMemberFlags(departmentID, headUserID, managerUserIDs, existing, userIDs)
}

func (uc *OrgAdmin) replaceDepartmentMemberFlags(
	departmentID uint,
	headUserID uint,
	managerUserIDs []uint,
	existing []entity.DepartmentMember,
	syncUserIDs []uint,
) error {
	prevManager := map[uint]bool{}
	prevHead := map[uint]bool{}
	userIDsInDept := map[uint]struct{}{}
	for _, member := range existing {
		prevManager[member.UserID] = member.IsManager
		prevHead[member.UserID] = member.IsHead
		userIDsInDept[member.UserID] = struct{}{}
	}
	if syncUserIDs != nil {
		userIDsInDept = map[uint]struct{}{}
		for _, userID := range syncUserIDs {
			if userID != 0 {
				userIDsInDept[userID] = struct{}{}
			}
		}
	}
	if headUserID != 0 {
		userIDsInDept[headUserID] = struct{}{}
	}
	explicitManagers := map[uint]bool{}

	for _, managerID := range managerUserIDs {
		if managerID == 0 || managerID == headUserID {
			continue
		}
		explicitManagers[managerID] = true
		userIDsInDept[managerID] = struct{}{}
	}

	roleByUser := map[uint]uint{}
	for _, member := range existing {
		if member.RoleID != 0 {
			roleByUser[member.UserID] = member.RoleID
		}
	}
	rows := make([]entity.DepartmentMember, len(userIDsInDept))
	var idx int
	for userID := range userIDsInDept {
		isHead := headUserID != 0 && userID == headUserID
		roleID := roleByUser[userID]
		if roleID == 0 {
			var err error
			roleID, err = uc.resolveRoleIDForUser(userID)
			if err != nil {
				return err
			}
		}
		rows[idx] = entity.DepartmentMember{
			DepartmentID: departmentID,
			UserID:       userID,
			RoleID:       roleID,
			IsHead:       isHead,
			IsManager: departmentMemberIsManager(
				userID, headUserID, managerUserIDs, explicitManagers, prevManager, prevHead,
			),
		}
		idx++
	}
	if err := uc.deptMemberRepo.ReplaceByDepartment(departmentID, rows); err != nil {
		return err
	}
	return uc.deptRepo.UpdateHeadUserID(departmentID, headUserID)
}

type CreateTeamInput struct {
	Name           string   `json:"name"`
	DepartmentUUID string   `json:"departmentUuid"`
	LeaderUUID     string   `json:"leaderUuid"`
	MemberUUIDs    []string `json:"memberUuids"`
}

func (uc *OrgAdmin) CreateTeam(input CreateTeamInput) (ret0 *outputmodel.TeamOptionOutput, err error) {
	const op = "org_admin_usecase.CreateTeam"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.String("department_uuid", input.DepartmentUUID),
		slog.String("leader_uuid", input.LeaderUUID),
		slog.Any("member_uuids", input.MemberUUIDs),
	)
	defer func() {
		done(err)
	}()
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, fmt.Errorf("チーム名を入力してください")
	}
	departmentID, err := uc.resolveDepartmentUUIDOptional(input.DepartmentUUID)
	if err != nil {
		return nil, err
	}
	if departmentID == 0 {
		return nil, fmt.Errorf("部署を指定してください")
	}
	leaderID, err := uc.resolveUserUUIDOptional(input.LeaderUUID)
	if err != nil {
		return nil, err
	}
	if leaderID != 0 {
		if _, err = uc.userRepo.GetByID(leaderID); err != nil {
			return nil, fmt.Errorf("チームリーダーが見つかりません")
		}
	}
	siblingTeams, err := uc.teamRepo.GetByDepartmentID(departmentID)
	if err != nil {
		return nil, err
	}
	memberIDs, err := uc.resolveUserUUIDs(input.MemberUUIDs)
	if err != nil {
		return nil, err
	}
	orderNo := maxTeamOrderNo(siblingTeams) + 1
	team := &entity.Team{Name: name, DepartmentID: departmentID, OrderNo: orderNo}
	if err = uc.inTx(func(txUC *OrgAdmin) error {
		if err = txUC.teamRepo.Create(team); err != nil {
			return err
		}
		if memberIDs != nil {
			for _, memberID := range memberIDs {
				isReader := memberID == leaderID
				if err = txUC.teamMemberRepo.Create(team.ID, memberID, isReader); err != nil {
					return err
				}
			}
			return nil
		}
		if leaderID != 0 {
			return txUC.applyTeamLeaderOnly(team.ID, leaderID)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	deptUUID, err := uc.departmentUUIDByID(team.DepartmentID)
	if err != nil {
		return nil, fmt.Errorf("部署のIDからUUIDへの変換に失敗しました: %w", err)
	}
	return &outputmodel.TeamOptionOutput{UUID: team.UUID.String(), Name: team.Name, DepartmentUUID: deptUUID}, nil
}

type UpdateTeamInput struct {
	Name        string   `json:"name"`
	MemberUUIDs []string `json:"memberUuids"`
	LeaderUUID  string   `json:"leaderUuid"`
}

func (uc *OrgAdmin) UpdateTeam(id uint, input UpdateTeamInput) (err error) {
	const op = "org_admin_usecase.UpdateTeam"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("team_id", uint64(id)),
		slog.String("leader_uuid", input.LeaderUUID),
		slog.Any("member_uuids", input.MemberUUIDs),
	)
	defer func() {
		done(err)
	}()
	team, err := uc.teamRepo.GetByID(id)
	if err != nil {
		return err
	}
	memberIDs, err := uc.resolveUserUUIDs(input.MemberUUIDs)
	if err != nil {
		return err
	}
	leaderID, err := uc.resolveUserUUIDOptional(input.LeaderUUID)
	if err != nil {
		return err
	}
	return uc.inTx(func(txUC *OrgAdmin) error {
		if input.Name != "" {
			team.Name = input.Name
			if err = txUC.teamRepo.UpdateByID(team); err != nil {
				return err
			}
		}
		if memberIDs != nil {
			want := map[uint]struct{}{}
			for _, memberID := range memberIDs {
				if memberID == 0 {
					continue
				}
				want[memberID] = struct{}{}
			}
			existing, err := txUC.teamMemberRepo.GetByTeamID(id)
			if err != nil {
				return err
			}
			byMember := map[uint]*entity.TeamMember{}
			for i := range existing {
				m := &existing[i]
				if prev, ok := byMember[m.MemberID]; ok {
					if err = txUC.teamMemberRepo.Delete(prev.ID); err != nil {
						return err
					}
				}
				byMember[m.MemberID] = m
			}
			for memberID, m := range byMember {
				if _, keep := want[memberID]; !keep {
					if err = txUC.teamMemberRepo.Delete(m.ID); err != nil {
						return err
					}
					delete(byMember, memberID)
				}
			}
			for memberID := range want {
				isReader := memberID == leaderID
				if m, ok := byMember[memberID]; ok {
					if m.IsReader != isReader {
						m.IsReader = isReader
						if err = txUC.teamMemberRepo.Update(m.ID, m); err != nil {
							return err
						}
					}
					continue
				}
				if err = txUC.teamMemberRepo.Create(id, memberID, isReader); err != nil {
					return err
				}
			}
			return nil
		}
		return txUC.applyTeamLeaderOnly(id, leaderID)
	})
}

func (uc *OrgAdmin) applyTeamLeaderOnly(teamID uint, leaderID uint) error {
	existing, err := uc.teamMemberRepo.GetByTeamID(teamID)
	if err != nil {
		return err
	}
	foundLeader := false
	for i := range existing {
		m := &existing[i]
		isReader := leaderID != 0 && m.MemberID == leaderID
		if isReader {
			foundLeader = true
		}
		if m.IsReader != isReader {
			m.IsReader = isReader
			if err := uc.teamMemberRepo.Update(m.ID, m); err != nil {
				return err
			}
		}
	}
	if leaderID != 0 && !foundLeader {
		return uc.teamMemberRepo.Create(teamID, leaderID, true)
	}
	return nil
}

func (uc *OrgAdmin) DeleteDepartment(id uint) (err error) {
	const op = "org_admin_usecase.DeleteDepartment"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("department_id", uint64(id)),
	)
	defer func() {
		done(err)
	}()
	isRoot, childIDs, err := uc.departmentMeta(id)
	if err != nil {
		return err
	}
	if len(childIDs) > 0 {
		return fmt.Errorf("子部署が存在するため削除できません")
	}
	teams, err := uc.teamRepo.GetByDepartmentID(id)
	if err != nil {
		return err
	}
	if len(teams) > 0 {
		return fmt.Errorf("チームが存在するため削除できません")
	}
	users, err := uc.userRepo.GetByDepartmentID(id)
	if err != nil {
		return err
	}
	if len(users) > 0 {
		return fmt.Errorf("所属ユーザが存在するため削除できません")
	}
	return uc.inTx(func(txUC *OrgAdmin) error {
		if err = txUC.deptMemberRepo.ReplaceByDepartment(id, nil); err != nil {
			return err
		}
		if isRoot {
			if err = txUC.hierarchyRepo.DeleteByParentDepartmentID(id); err != nil {
				return err
			}
		} else {
			parents, err := txUC.hierarchyRepo.GetByChildDepartmentID(id)
			if err != nil {
				return err
			}
			for _, p := range parents {
				if err = txUC.hierarchyRepo.Delete(p.ID); err != nil {
					return err
				}
			}
		}
		return txUC.deptRepo.Delete(id)
	})
}

func (uc *OrgAdmin) DeleteTeam(id uint) (err error) {
	const op = "org_admin_usecase.DeleteTeam"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("team_id", uint64(id)),
	)
	defer func() {
		done(err)
	}()
	members, err := uc.teamMemberRepo.GetByTeamID(id)
	if err != nil {
		return err
	}
	return uc.inTx(func(txUC *OrgAdmin) error {
		for _, m := range members {
			if err = txUC.teamMemberRepo.Delete(m.ID); err != nil {
				return err
			}
		}
		return txUC.teamRepo.Delete(id)
	})
}

type CreateDepartmentInput struct {
	Name                 string   `json:"name"`
	ParentDepartmentUUID string   `json:"parentDepartmentUuid"`
	HeadUserUUID         string   `json:"headUserUuid"`
	ManagerUserUUIDs     []string `json:"managerUserUuids"`
	UserUUIDs            []string `json:"userUuids"`
}

func (uc *OrgAdmin) CreateDepartment(input CreateDepartmentInput) (ret0 *outputmodel.DepartmentOptionOutput, err error) {
	const op = "org_admin_usecase.CreateDepartment"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.String("parent_department_uuid", input.ParentDepartmentUUID),
		slog.String("head_user_uuid", input.HeadUserUUID),
		slog.Any("manager_user_uuids", input.ManagerUserUUIDs),
		slog.Any("user_uuids", input.UserUUIDs),
	)
	defer func() {
		done(err)
	}()
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, fmt.Errorf("部署名を入力してください")
	}
	headUserID, err := uc.resolveUserUUIDOptional(input.HeadUserUUID)
	if err != nil {
		return nil, err
	}
	if headUserID != 0 {
		if err = uc.validateDepartmentLeaderCandidate(headUserID); err != nil {
			return nil, err
		}
	}
	parentDepartmentID, err := uc.resolveDepartmentUUIDOptional(input.ParentDepartmentUUID)
	if err != nil {
		return nil, err
	}
	depts, err := uc.deptRepo.GetAll()
	if err != nil {
		return nil, err
	}
	hierarchies, err := uc.hierarchyRepo.GetAll()
	if err != nil {
		return nil, err
	}
	parentByChild, childSet := buildParentMaps(hierarchies)
	siblings := collectDepartmentSiblingsForParent(depts, parentByChild, childSet, parentDepartmentID)
	orderNo := maxDepartmentOrderNo(siblings) + 1
	managerUserIDs, err := uc.resolveUserUUIDs(input.ManagerUserUUIDs)
	if err != nil {
		return nil, err
	}
	if err = uc.validateDepartmentLeadersCandidate(managerUserIDs); err != nil {
		return nil, err
	}
	userIDs, err := uc.resolveUserUUIDs(input.UserUUIDs)
	if err != nil {
		return nil, err
	}
	dept := &entity.Department{Name: name, OrderNo: orderNo}
	if parentDepartmentID > 0 {
		if _, err = uc.deptRepo.GetByID(parentDepartmentID); err != nil {
			return nil, fmt.Errorf("親部署が見つかりません")
		}
	}
	if err = uc.inTx(func(txUC *OrgAdmin) error {
		if err = txUC.deptRepo.Create(dept); err != nil {
			return err
		}
		if parentDepartmentID > 0 {
			if parentDepartmentID == dept.ID {
				return fmt.Errorf("自分自身を親部署に指定できません")
			}
			if err = txUC.hierarchyRepo.Create(parentDepartmentID, dept.ID); err != nil {
				return err
			}
		}
		if userIDs != nil {
			return txUC.syncDepartmentMemberFlags(dept.ID, userIDs, headUserID, managerUserIDs)
		}
		if headUserID != 0 || len(managerUserIDs) > 0 {
			return txUC.applyDepartmentHeadOnly(dept.ID, headUserID, managerUserIDs)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return &outputmodel.DepartmentOptionOutput{UUID: dept.UUID.String(), Name: dept.Name}, nil
}

func (uc *OrgAdmin) ListDepartmentOptions() (ret0 []outputmodel.DepartmentOptionOutput, err error) {
	const op = "org_admin_usecase.ListDepartmentOptions"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op)
	defer func() {
		done(err)
	}()
	depts, err := uc.deptRepo.GetAll()
	if err != nil {
		return nil, err
	}
	hierarchies, err := uc.hierarchyRepo.GetAll()
	if err != nil {
		return nil, err
	}
	childSet := map[uint]bool{}
	for _, h := range hierarchies {
		childSet[h.ChildDepartmentID] = true
	}
	out := make([]outputmodel.DepartmentOptionOutput, len(depts))
	for idx, d := range depts {
		out[idx] = outputmodel.DepartmentOptionOutput{
			UUID:   d.UUID.String(),
			Name:   d.Name,
			IsRoot: !childSet[d.ID],
		}
	}
	return out, nil
}

func (uc *OrgAdmin) ListTeamOptions() (ret0 []outputmodel.TeamOptionOutput, err error) {
	const op = "org_admin_usecase.ListTeamOptions"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op)
	defer func() {
		done(err)
	}()
	teams, err := uc.teamRepo.GetAll()
	if err != nil {
		return nil, err
	}
	out := make([]outputmodel.TeamOptionOutput, len(teams))
	for idx, t := range teams {
		out[idx] = outputmodel.TeamOptionOutput{
			UUID:           t.UUID.String(),
			Name:           t.Name,
			DepartmentName: t.Department.Name,
			DepartmentUUID: t.Department.UUID.String(),
		}
	}
	return out, nil
}

func memberRoleNameForDepartment(members []entity.DepartmentMember, departmentID uint) string {
	for _, m := range members {
		if m.DepartmentID == departmentID && m.Role != nil {
			return m.Role.Name
		}
	}
	for _, m := range members {
		if m.Role != nil {
			return m.Role.Name
		}
	}
	return ""
}

func (uc *OrgAdmin) resolveRoleIDForUser(userID uint) (uint, error) {
	memberships, err := uc.deptMemberRepo.GetByUserID(userID)
	if err != nil {
		return 0, err
	}
	for _, m := range memberships {
		if m.RoleID != 0 {
			return m.RoleID, nil
		}
	}
	return 0, fmt.Errorf("役職を選択してください")
}
