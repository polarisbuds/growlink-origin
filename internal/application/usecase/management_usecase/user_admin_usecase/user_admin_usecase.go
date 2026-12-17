package user_admin_usecase

import (
	"context"
	"errors"
	"fmt"
	outputmodel "growlink/internal/application/model/output_model"
	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"
	"growlink/internal/shared/config"
	"growlink/internal/shared/crypto"
	logutils "growlink/internal/shared/logUtils"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

type UserAdmin struct {
	userRepo       repository_interface.UserRepository
	deptMemberRepo repository_interface.DepartmentMemberRepository
	teamMemberRepo repository_interface.TeamMemberRepository
	deptRepo       repository_interface.DepartmentRepository
	teamRepo       repository_interface.TeamRepository
	roleRepo       repository_interface.RoleRepository
	tx             repository_interface.Transactor
}

func NewUserAdmin(
	userRepo repository_interface.UserRepository,
	deptMemberRepo repository_interface.DepartmentMemberRepository,
	teamMemberRepo repository_interface.TeamMemberRepository,
	deptRepo repository_interface.DepartmentRepository,
	teamRepo repository_interface.TeamRepository,
	roleRepo repository_interface.RoleRepository,
	tx repository_interface.Transactor,
) *UserAdmin {
	return &UserAdmin{
		userRepo:       userRepo,
		deptMemberRepo: deptMemberRepo,
		teamMemberRepo: teamMemberRepo,
		deptRepo:       deptRepo,
		teamRepo:       teamRepo,
		roleRepo:       roleRepo,
		tx:             tx,
	}
}

func (uc *UserAdmin) UserIsActive(userID uint) (bool, error) {
	user, err := uc.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return !user.Suspended, nil
}

func (uc *UserAdmin) ListUsers() (ret0 []outputmodel.ManagementUserOutput, err error) {
	const op = "user_admin_usecase.ListUsers"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op)
	defer func() {
		done(err)
	}()
	users, err := uc.userRepo.GetAll()
	if err != nil {
		return nil, err
	}
	return uc.buildManagementUserOutputs(users)
}

type ManagementUsersListFilter struct {
	Text            string
	DepartmentUUIDs []uuid.UUID
	AccountStatus   string
}

func (f ManagementUsersListFilter) hasCondition() bool {
	if f.Text != "" {
		return true
	}
	if len(f.DepartmentUUIDs) > 0 {
		return true
	}
	if f.AccountStatus == "active" || f.AccountStatus == "suspended" || f.AccountStatus == "deleted" {
		return true
	}
	return false
}

func (f ManagementUsersListFilter) deletedOnly() bool {
	return f.AccountStatus == "deleted"
}

func (f ManagementUsersListFilter) suspendedFilter() *bool {
	switch f.AccountStatus {
	case "active":
		v := false
		return &v
	case "suspended":
		v := true
		return &v
	default:
		return nil
	}
}

func (uc *UserAdmin) ListUsersPaged(filter ManagementUsersListFilter, page, size int) (ret0 outputmodel.ManagementUsersPageOutput, err error) {
	const op = "user_admin_usecase.ListUsersPaged"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Any("department_uuids", filter.DepartmentUUIDs),
	)
	defer func() {
		done(err)
	}()
	if page < 1 {
		page = 1
	}

	var users []entity.User
	if filter.hasCondition() {
		deptUUIDs := make([]string, len(filter.DepartmentUUIDs))
		for idx, departmentUUID := range filter.DepartmentUUIDs {
			deptUUIDs[idx] = departmentUUID.String()
		}
		hasDeptFilter := len(deptUUIDs) > 0
		deptMemberUserUUIDs := []string{}
		if hasDeptFilter {
			depts, err := uc.deptRepo.GetByUUIDs(deptUUIDs)
			if err != nil {
				return outputmodel.ManagementUsersPageOutput{}, err
			}
			deptIDs := make([]uint, len(depts))
			for idx, dept := range depts {
				deptIDs[idx] = dept.ID
			}

			var departmentMemberByDeptUUID map[uint][]entity.DepartmentMember
			if filter.deletedOnly() {
				departmentMemberByDeptUUID, err = uc.deptMemberRepo.GetByDepartmentIDsUnscoped(deptIDs)
			} else {
				departmentMemberByDeptUUID, err = uc.deptMemberRepo.GetByDepartmentIDs(deptIDs)
			}
			if err != nil {
				return outputmodel.ManagementUsersPageOutput{}, err
			}

			deptMemberUserUUIDSet := map[string]struct{}{}
			for _, departmentMembers := range departmentMemberByDeptUUID {
				for _, member := range departmentMembers {
					if member.User == nil {
						continue
					}
					deptMemberUserUUIDSet[member.User.UUID.String()] = struct{}{}
				}
			}
			deptMemberUserUUIDs = make([]string, len(deptMemberUserUUIDSet))
			var idx int
			for userUUID := range deptMemberUserUUIDSet {
				deptMemberUserUUIDs[idx] = userUUID
				idx++
			}
		}
		var suspended *bool
		if !filter.deletedOnly() {
			suspended = filter.suspendedFilter()
		}
		users, err = uc.userRepo.GetByFilter(filter.Text, hasDeptFilter, deptMemberUserUUIDs, suspended, filter.deletedOnly())
	} else {
		users, err = uc.userRepo.GetAll()
	}
	if err != nil {
		return outputmodel.ManagementUsersPageOutput{}, err
	}

	pageUsers := sliceManagementUsersPage(users, page, size)
	items, err := uc.buildManagementUserOutputs(pageUsers)
	if err != nil {
		return outputmodel.ManagementUsersPageOutput{}, err
	}
	return outputmodel.ManagementUsersPageOutput{
		Items:    items,
		Total:    len(users),
		Page:     page,
		PageSize: size,
	}, nil
}

func (uc *UserAdmin) buildManagementUserOutputs(users []entity.User) ([]outputmodel.ManagementUserOutput, error) {
	group, _ := errgroup.WithContext(context.Background())

	roleIDToUUID := map[uint]string{}
	roleUUIDToName := map[string]string{}
	deptIDToUUID := map[uint]string{}
	deptUUIDToName := map[string]string{}
	group.Go(func() error {
		roles, err := uc.roleRepo.GetAll()
		if err != nil {
			return err
		}
		for _, role := range roles {
			roleIDToUUID[role.ID] = role.UUID.String()
		}
		for _, role := range roles {
			roleUUIDToName[role.UUID.String()] = role.Name
		}

		depts, err := uc.deptRepo.GetAll()
		if err != nil {
			return err
		}
		for _, dept := range depts {
			u := dept.UUID.String()
			deptIDToUUID[dept.ID] = u
			deptUUIDToName[u] = dept.Name
		}
		return nil
	})

	out := make([]outputmodel.ManagementUserOutput, len(users))
	userIDs := make([]uint, len(users))
	for idx, user := range users {
		userIDs[idx] = user.ID
	}

	if err := group.Wait(); err != nil {
		return nil, err
	}

	includeDeletedMemberships := false
	for idx := range users {
		if users[idx].DeletedAt.Valid {
			includeDeletedMemberships = true
			break
		}
	}

	departmentsMapByUserID := map[uint][]outputmodel.UserDepartmentAssignmentOutput{}
	group.Go(func() (err error) {
		departmentsMapByUserID, err = uc.loadDepartmentAssignmentsByUserIDs(userIDs, deptIDToUUID, roleIDToUUID, includeDeletedMemberships)
		if err != nil {
			return err
		}
		return nil
	})

	teamsMapByUserID := map[uint][]outputmodel.UserTeamAssignmentOutput{}
	group.Go(func() (err error) {
		teamsMapByUserID, err = uc.loadTeamAssignmentsByUserIDs(userIDs, includeDeletedMemberships)
		if err != nil {
			return err
		}
		return nil
	})

	if err := group.Wait(); err != nil {
		return nil, err
	}

	for idx, u := range users {
		departments := departmentsMapByUserID[u.ID]
		deptName, deptUUID, roleName, roleUUID := "", "", "", ""

		if len(departments) > 0 {
			deptUUID = departments[0].DepartmentUUID
			roleUUID = departments[0].RoleUUID
			deptName = deptUUIDToName[deptUUID]
			roleName = roleUUIDToName[roleUUID]
		}

		out[idx] = outputmodel.ManagementUserOutput{
			UUID:           u.UUID.String(),
			Name:           u.Name,
			Email:          u.Email,
			ImageURI:       u.ImageURI,
			Authority:      u.Authority.String(),
			SystemRole:     u.SystemRole.String(),
			DepartmentUUID: deptUUID,
			DepartmentName: deptName,
			RoleUUID:       roleUUID,
			RoleName:       roleName,
			Departments:    departments,
			Teams:          teamsMapByUserID[u.ID],
			Suspended:      u.Suspended,
			Deleted:        u.DeletedAt.Valid,
		}
	}

	return out, nil
}

func (uc *UserAdmin) loadDepartmentAssignments(userID uint, deptIDToUUID map[uint]string, roleIDToUUID map[uint]string) ([]outputmodel.UserDepartmentAssignmentOutput, error) {
	members, err := uc.deptMemberRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	out := make([]outputmodel.UserDepartmentAssignmentOutput, 0, len(members))
	for _, member := range members {
		if member.DepartmentID == 0 || member.RoleID == 0 {
			continue
		}
		out = append(out, outputmodel.UserDepartmentAssignmentOutput{
			DepartmentName: member.Department.Name,
			DepartmentUUID: deptIDToUUID[member.DepartmentID],
			RoleUUID:       roleIDToUUID[member.RoleID],
		})
	}
	return out, nil
}

func (uc *UserAdmin) loadDepartmentAssignmentsByUserIDs(userIDs []uint, deptIDToUUID map[uint]string, roleIDToUUID map[uint]string, includeDeletedMemberships bool) (map[uint][]outputmodel.UserDepartmentAssignmentOutput, error) {
	var departmentMembersByUserID map[uint][]entity.DepartmentMember
	var err error
	if includeDeletedMemberships {
		departmentMembersByUserID, err = uc.deptMemberRepo.GetByUserIDsUnscoped(userIDs)
	} else {
		departmentMembersByUserID, err = uc.deptMemberRepo.GetByUserIDs(userIDs)
	}
	if err != nil {
		return nil, err
	}

	departmentAssingmentByUserIDMap := map[uint][]outputmodel.UserDepartmentAssignmentOutput{}
	for userID, members := range departmentMembersByUserID {
		for _, member := range members {
			if member.DepartmentID == 0 || member.RoleID == 0 {
				continue
			}
			if _, ok := departmentAssingmentByUserIDMap[userID]; !ok {
				departmentAssingmentByUserIDMap[userID] = []outputmodel.UserDepartmentAssignmentOutput{}
			}
			departmentName := ""
			if member.Department != nil {
				departmentName = member.Department.Name
			}
			departmentAssingmentByUserIDMap[userID] = append(departmentAssingmentByUserIDMap[userID], outputmodel.UserDepartmentAssignmentOutput{
				DepartmentName: departmentName,
				DepartmentUUID: deptIDToUUID[member.DepartmentID],
				RoleUUID:       roleIDToUUID[member.RoleID],
			})
		}
	}
	return departmentAssingmentByUserIDMap, nil
}

func (uc *UserAdmin) loadTeamAssignments(userID uint) ([]outputmodel.UserTeamAssignmentOutput, error) {
	members, err := uc.teamMemberRepo.GetByMemberID(userID)
	if err != nil {
		return nil, err
	}
	teams, err := uc.teamRepo.GetAll()
	if err != nil {
		return nil, err
	}
	teamIDToUUID := map[uint]string{}
	for _, team := range teams {
		teamIDToUUID[team.ID] = team.UUID.String()
	}
	out := make([]outputmodel.UserTeamAssignmentOutput, 0)
	seen := map[uint]struct{}{}
	for _, member := range members {
		if member.TeamID == 0 {
			continue
		}
		if _, ok := seen[member.TeamID]; ok {
			continue
		}
		seen[member.TeamID] = struct{}{}
		out = append(out, outputmodel.UserTeamAssignmentOutput{
			TeamUUID: teamIDToUUID[member.TeamID],
			IsLeader: member.IsReader,
		})
	}
	return out, nil
}

func (uc *UserAdmin) loadTeamAssignmentsByUserIDs(userIDs []uint, includeDeletedMemberships bool) (map[uint][]outputmodel.UserTeamAssignmentOutput, error) {
	group, _ := errgroup.WithContext(context.Background())
	var err error

	teamMemberMapByMemberID := map[uint][]entity.TeamMember{}
	group.Go(func() error {
		var err error
		if includeDeletedMemberships {
			teamMemberMapByMemberID, err = uc.teamMemberRepo.GetByMemberIDsUnscoped(userIDs)
		} else {
			teamMemberMapByMemberID, err = uc.teamMemberRepo.GetByMemberIDs(userIDs)
		}
		if err != nil {
			return err
		}
		return nil
	})

	teams, err := uc.teamRepo.GetAll()
	if err != nil {
		return nil, err
	}
	teamIDToUUID := map[uint]string{}
	for _, team := range teams {
		teamIDToUUID[team.ID] = team.UUID.String()
	}

	if err = group.Wait(); err != nil {
		return nil, err
	}
	return teamAssignmentsByMemberID(teamMemberMapByMemberID, teamIDToUUID), nil
}

func teamAssignmentsByMemberID(teamMemberMapByMemberID map[uint][]entity.TeamMember, teamIDToUUID map[uint]string) map[uint][]outputmodel.UserTeamAssignmentOutput {
	out := map[uint][]outputmodel.UserTeamAssignmentOutput{}
	for _, teamMembers := range teamMemberMapByMemberID {
		seen := map[uint]struct{}{}
		for _, teamMember := range teamMembers {
			if teamMember.TeamID == 0 {
				continue
			}
			if _, ok := seen[teamMember.TeamID]; ok {
				continue
			}
			seen[teamMember.TeamID] = struct{}{}
			if _, ok := out[teamMember.MemberID]; !ok {
				out[teamMember.MemberID] = []outputmodel.UserTeamAssignmentOutput{}
			}
			out[teamMember.MemberID] = append(out[teamMember.MemberID], outputmodel.UserTeamAssignmentOutput{
				TeamUUID: teamIDToUUID[teamMember.TeamID],
				IsLeader: teamMember.IsReader,
			})
		}
	}
	return out
}

type DepartmentAssignmentInput struct {
	DepartmentUuid string `json:"departmentUuid"`
	RoleUuid       string `json:"roleUuid"`
}

type TeamAssignmentInput struct {
	TeamUuid string `json:"teamUuid"`
}

type CreateUserInput struct {
	Name        string                      `json:"name"`
	Email       string                      `json:"email"`
	Departments []DepartmentAssignmentInput `json:"departments"`
	Teams       []TeamAssignmentInput       `json:"teams"`
	Password    string                      `json:"password"`
}

func (uc *UserAdmin) CreateUser(input CreateUserInput) (ret0 *outputmodel.ManagementUserOutput, err error) {
	const op = "user_admin_usecase.CreateUser"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Any("department_assignments", input.Departments),
	)
	defer func() {
		done(err)
	}()
	name := strings.TrimSpace(input.Name)
	email := strings.TrimSpace(input.Email)
	if name == "" {
		return nil, fmt.Errorf("氏名を入力してください")
	}
	if email == "" {
		return nil, fmt.Errorf("メールを入力してください")
	}
	if len(input.Departments) == 0 {
		return nil, fmt.Errorf("所属部署を選択してください")
	}
	departments, err := uc.resolveDepartmentAssignments(input.Departments)
	if err != nil {
		return nil, err
	}
	teamsResolved, err := uc.resolveTeamAssignments(input.Teams)
	if err != nil {
		return nil, err
	}
	existing, err := uc.userRepo.GetByEmail(email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("このメールアドレスは既に登録されています")
	}
	user := &entity.User{
		Name:       name,
		Email:      email,
		Authority:  valueobject.AuthorityGeneral,
		SystemRole: valueobject.SystemRoleNone,
		Suspended:  false,
	}
	if strings.TrimSpace(input.Password) != "" {
		hashed, err := crypto.HashPassword(strings.TrimSpace(input.Password), config.GetPepper())
		if err != nil {
			return nil, err
		}
		user.Password = &hashed
	}
	if err := uc.inTx(func(ua *UserAdmin) error {
		if err = ua.userRepo.Create(user); err != nil {
			return err
		}
		if err = ua.syncAffiliations(user.ID, departments, teamsResolved); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("ユーザの作成と部署の同期に失敗しました: %w", err)
	}
	teams, err := uc.loadTeamAssignments(user.ID)
	if err != nil {
		return nil, err
	}
	listed, err := uc.departmentAssignmentsOutput(departments)
	if err != nil {
		return nil, err
	}
	deptUUID, roleUUID := listed[0].DepartmentUUID, listed[0].RoleUUID
	return &outputmodel.ManagementUserOutput{
		UUID:           user.UUID.String(),
		Name:           user.Name,
		Email:          user.Email,
		Authority:      user.Authority.String(),
		SystemRole:     user.SystemRole.String(),
		DepartmentUUID: deptUUID,
		RoleUUID:       roleUUID,
		Departments:    listed,
		Teams:          teams,
		Suspended:      user.Suspended,
	}, nil
}

type UpdateUserInput struct {
	Authority   string                      `json:"authority"`
	SystemRole  string                      `json:"systemRole"`
	Departments []DepartmentAssignmentInput `json:"departments"`
	Teams       []TeamAssignmentInput       `json:"teams"`
	Suspended   *bool                       `json:"suspended"`
}

func (uc *UserAdmin) UpdateUser(userID uint, input UpdateUserInput) (err error) {
	const op = "user_admin_usecase.UpdateUser"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
		slog.Any("department_assignments", input.Departments),
	)
	defer func() {
		done(err)
	}()
	user, err := uc.userRepo.GetByID(userID)
	if err != nil {
		return err
	}
	if len(input.Departments) == 0 {
		return fmt.Errorf("所属部署を選択してください")
	}
	departments, err := uc.resolveDepartmentAssignments(input.Departments)
	if err != nil {
		return err
	}
	teamsResolved, err := uc.resolveTeamAssignments(input.Teams)
	if err != nil {
		return err
	}
	columns, err := userColumnChanges(user, input, departments)
	if err != nil {
		return err
	}
	return uc.inTx(func(txUC *UserAdmin) error {
		if len(columns) > 0 {
			if err = txUC.userRepo.UpdateColumns(user.ID, columns); err != nil {
				return err
			}
		}
		return txUC.syncAffiliations(userID, departments, teamsResolved)
	})
}

func userColumnChanges(user *entity.User, input UpdateUserInput, departments []deptAssignmentResolved) (map[string]any, error) {
	columns := map[string]any{}
	if input.Authority != "" {
		auth, err := valueobject.ParseAuthority(input.Authority)
		if err != nil {
			return nil, err
		}
		if user.Authority != auth {
			columns["authority"] = auth.Int()
		}
	}
	if input.SystemRole != "" {
		role, err := valueobject.ParseSystemRole(input.SystemRole)
		if err != nil {
			return nil, err
		}
		if user.SystemRole != role {
			columns["system_role"] = role.Int()
		}
	}
	if input.Suspended != nil && user.Suspended != *input.Suspended {
		columns["suspended"] = *input.Suspended
	}
	return columns, nil
}

func diffIDs(existing, desired []uint) (remove, add []uint) {
	have := map[uint]struct{}{}
	for _, id := range existing {
		have[id] = struct{}{}
	}
	want := map[uint]struct{}{}
	for _, id := range desired {
		want[id] = struct{}{}
	}
	for id := range have {
		if _, ok := want[id]; !ok {
			remove = append(remove, id)
		}
	}
	for id := range want {
		if _, ok := have[id]; !ok {
			add = append(add, id)
		}
	}
	return remove, add
}

func (uc *UserAdmin) syncAffiliations(userID uint, departments []deptAssignmentResolved, teams []teamAssignmentResolved) error {
	allowed, err := uc.syncDepartmentAssignments(userID, departments)
	if err != nil {
		return err
	}
	return uc.syncTeamMemberships(userID, teams, allowed)
}

func (uc *UserAdmin) syncDepartmentAssignments(userID uint, rows []deptAssignmentResolved) (map[uint]struct{}, error) {
	roles, err := uc.roleRepo.GetAll()
	if err != nil {
		return nil, err
	}
	roleNameByID := map[uint]string{}
	for _, role := range roles {
		roleNameByID[role.ID] = role.Name
	}
	want := make([]struct {
		departmentID uint
		roleID       uint
	}, 0, len(rows))
	allowed := map[uint]struct{}{}
	for _, row := range rows {
		if row.DepartmentID == 0 {
			return nil, fmt.Errorf("所属部署を選択してください")
		}
		if _, dup := allowed[row.DepartmentID]; dup {
			return nil, fmt.Errorf("同じ部署を重複して登録できません")
		}
		if _, ok := roleNameByID[row.RoleID]; !ok {
			return nil, fmt.Errorf("役職を選択してください")
		}
		allowed[row.DepartmentID] = struct{}{}
		want = append(want, struct {
			departmentID uint
			roleID       uint
		}{
			departmentID: row.DepartmentID,
			roleID:       row.RoleID,
		})
	}

	membersOfUser, err := uc.deptMemberRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	previous := map[uint]struct{}{}
	for _, member := range membersOfUser {
		previous[member.DepartmentID] = struct{}{}
	}

	syncRows := make([]entity.DepartmentMember, len(want))
	for i, row := range want {
		syncRows[i] = entity.DepartmentMember{
			DepartmentID: row.departmentID,
			UserID:       userID,
			RoleID:       row.roleID,
		}
	}
	if err := uc.deptMemberRepo.SyncUserDepartments(userID, syncRows); err != nil {
		return nil, err
	}

	removedIDs := make([]uint, 0)
	for id := range previous {
		if _, keep := allowed[id]; !keep {
			removedIDs = append(removedIDs, id)
		}
	}
	if len(removedIDs) == 0 {
		return allowed, nil
	}
	depts, err := uc.deptRepo.GetByIDs(removedIDs)
	if err != nil {
		return nil, err
	}
	for _, dept := range depts {
		if dept.HeadUserID == userID {
			if err := uc.deptRepo.UpdateHeadUserID(dept.ID, 0); err != nil {
				return nil, err
			}
		}
	}

	return allowed, nil
}

func (uc *UserAdmin) syncTeamMemberships(userID uint, resolvedTeams []teamAssignmentResolved, allowedDepartments map[uint]struct{}) error {
	want := map[uint]struct{}{}
	teamIDs := []uint{}
	for _, row := range resolvedTeams {
		teamIDs = append(teamIDs, row.TeamID)
	}

	teams, err := uc.teamRepo.GetByIDs(teamIDs)
	if err != nil {
		return fmt.Errorf("チームの取得に失敗しました: %w", err)
	}

	for _, team := range teams {
		if _, ok := allowedDepartments[team.DepartmentID]; !ok {
			return fmt.Errorf("選択した部署に属さないチームは登録できません")
		}
		want[team.ID] = struct{}{}
	}

	existing, err := uc.teamMemberRepo.GetByMemberID(userID)
	if err != nil {
		return err
	}
	have := map[uint]struct{}{}
	for _, member := range existing {
		if _, ok := want[member.TeamID]; !ok {
			if err := uc.teamMemberRepo.Delete(member.ID); err != nil {
				return err
			}
			continue
		}
		have[member.TeamID] = struct{}{}
	}
	for teamID := range want {
		if _, ok := have[teamID]; ok {
			continue
		}
		if err := uc.teamMemberRepo.Create(teamID, userID, false); err != nil {
			return err
		}
	}
	return nil
}

func (uc *UserAdmin) SetUsersSuspended(uuids []string, suspended bool) (err error) {
	const op = "user_admin_usecase.SetUsersSuspended"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Any("user_uuids", uuids),
		slog.Bool("suspended", suspended),
	)
	defer func() {
		done(err)
	}()
	if len(uuids) == 0 {
		return fmt.Errorf("対象のユーザが選択されていません")
	}

	users, err := uc.userRepo.GetByUUIDs(uuids)
	if err != nil {
		return err
	}
	if err = errIfAnyUserUUIDMissing(uuids, users); err != nil {
		return err
	}
	ids := make([]uint, len(users))
	for idx, user := range users {
		ids[idx] = user.ID
	}
	return uc.userRepo.SetSuspendedByIDs(ids, suspended)
}

func (uc *UserAdmin) DeleteUserByUUID(userUUID string, operatorID uint) (err error) {
	const op = "user_admin_usecase.DeleteUserByUUID"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.String("user_uuid", userUUID),
		slog.Uint64("operator_id", uint64(operatorID)),
	)
	defer func() {
		done(err)
	}()
	parsed, err := uuid.Parse(userUUID)
	if err != nil {
		return fmt.Errorf("invalid user uuid")
	}
	user, err := uc.userRepo.GetByUUID(parsed)
	if err != nil {
		return err
	}
	if !user.Suspended {
		return fmt.Errorf("停止済みのアカウントのみ削除できます")
	}
	if user.ID == operatorID {
		return fmt.Errorf("自分自身のアカウントは削除できません")
	}
	return uc.userRepo.SoftDeleteByID(user.ID)
}

func errIfAnyUserUUIDMissing(requested []string, users []entity.User) error {
	found := make(map[string]struct{}, len(users))
	for idx := range users {
		found[strings.ToLower(users[idx].UUID.String())] = struct{}{}
	}
	seen := make(map[string]struct{}, len(requested))
	for _, raw := range requested {
		key := strings.ToLower(strings.TrimSpace(raw))
		if key == "" {
			continue
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		if _, ok := found[key]; !ok {
			return fmt.Errorf("指定されたユーザが見つかりません")
		}
	}
	return nil
}

func (uc *UserAdmin) setUserIDsByUUIDs(uuids []string) (ids []uint, err error) {
	if len(uuids) == 0 {
		return nil, fmt.Errorf("対象のユーザが選択されていません")
	}
	users, err := uc.userRepo.GetByUUIDs(uuids)
	if err != nil {
		return nil, err
	}
	if err = errIfAnyUserUUIDMissing(uuids, users); err != nil {
		return nil, err
	}
	ids = make([]uint, len(users))
	for idx, user := range users {
		ids[idx] = user.ID
	}
	return ids, nil
}

func (uc *UserAdmin) SetUsersAuthority(uuids []string, authority string) (err error) {
	const op = "user_admin_usecase.SetUsersAuthority"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Any("user_uuids", uuids),
		slog.String("authority", authority),
	)
	defer func() {
		done(err)
	}()
	parsed, err := valueobject.ParseAuthority(authority)
	if err != nil {
		return err
	}
	ids, err := uc.setUserIDsByUUIDs(uuids)
	if err != nil {
		return err
	}
	return uc.userRepo.SetAuthorityByIDs(ids, parsed.Int())
}

func (uc *UserAdmin) SetUsersSystemRole(uuids []string, systemRole string) (err error) {
	const op = "user_admin_usecase.SetUsersSystemRole"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Any("user_uuids", uuids),
		slog.String("system_role", systemRole),
	)
	defer func() {
		done(err)
	}()
	parsed, err := valueobject.ParseSystemRole(systemRole)
	if err != nil {
		return err
	}
	ids, err := uc.setUserIDsByUUIDs(uuids)
	if err != nil {
		return err
	}
	return uc.userRepo.SetSystemRoleByIDs(ids, parsed.Int())
}

func ValidateLineWorksLocalID(id string) error {
	if strings.Contains(id, "@") {
		return fmt.Errorf("LINE WORKS ID に @ を含めることはできません")
	}
	return nil
}
