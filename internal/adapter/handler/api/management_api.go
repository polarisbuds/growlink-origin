package api

import (
	"net/http"

	"growlink/internal/adapter/handler/authctx"
	outputmodel "growlink/internal/application/model/output_model"
	"growlink/internal/application/usecase/lineworks_usecase"
	line_works_messages_usecase "growlink/internal/application/usecase/management_usecase/line_works_messages_usecase"
	org_admin_usecase "growlink/internal/application/usecase/management_usecase/org_admin_usecase"
	periodic_meeting_ignore_usecase "growlink/internal/application/usecase/management_usecase/periodic_meeting_ignore_usecase"
	remind_settings_usecase "growlink/internal/application/usecase/management_usecase/remind_settings_usecase"
	role_admin_usecase "growlink/internal/application/usecase/management_usecase/role_admin_usecase"
	user_admin_usecase "growlink/internal/application/usecase/management_usecase/user_admin_usecase"
	"growlink/internal/domain/valueobject"

	"errors"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func (h *Handler) CreateManagementUser(c *echo.Context) error {
	var req user_admin_usecase.CreateUserInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	user, err := h.deps.Management.UserAdmin.CreateUser(req)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusCreated, user)
}

func (h *Handler) ListManagementUsers(c *echo.Context) error {
	q, err := parseManagementUsersListQuery(c)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}

	if q.All {
		payload, err := h.loadStableMaster(c, masterUserKeys(), func() (any, error) {
			users, listErr := h.deps.Management.UserAdmin.ListUsers()
			if listErr != nil {
				return nil, listErr
			}
			ps := len(users)
			if ps == 0 || q.Size == 0 {
				ps = user_admin_usecase.ManagementUsersPageSize
			}
			return outputmodel.ManagementUsersPageOutput{
				Items:    users,
				Total:    len(users),
				Page:     1,
				PageSize: ps,
			}, nil
		})
		if err != nil {
			return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
		}
		return c.JSON(http.StatusOK, payload)
	}

	pageSize := q.Size
	if pageSize == 0 {
		pageSize = user_admin_usecase.ManagementUsersPageSize
	}
	accountStatus := q.AccountStatus
	if accountStatus == "all" {
		accountStatus = ""
	}
	payload, err := h.loadStableMaster(c, masterUserKeys(), func() (any, error) {
		return h.deps.Management.UserAdmin.ListUsersPaged(user_admin_usecase.ManagementUsersListFilter{
			Text:            q.Text,
			DepartmentUUIDs: q.DepartmentUUIDs,
			AccountStatus:   accountStatus,
		}, q.Page, pageSize)
	})
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, payload)
}

func (h *Handler) UpdateManagementUser(c *echo.Context) error {
	var req user_admin_usecase.UpdateUserInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.UserAdmin.UpdateUserByUUID(c.Param("uuid"), req); err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) DeleteManagementUser(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	if err := h.deps.Management.UserAdmin.DeleteUserByUUID(c.Param("uuid"), claims.UserID); err != nil {
		if err == gorm.ErrRecordNotFound {
			return writeAPIError(c, http.StatusNotFound, MsgNotFound)
		}
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	if err := h.deps.SettingRm.RemoveIconByUserUUID(c.Param("uuid")); err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) SuspendManagementUsers(c *echo.Context) error {
	var req struct {
		UUIDs     []string `json:"uuids"`
		Suspended *bool    `json:"suspended"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	suspended := true
	if req.Suspended != nil {
		suspended = *req.Suspended
	}
	if err := h.deps.Management.UserAdmin.SetUsersSuspended(req.UUIDs, suspended); err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) SetManagementUsersAuthority(c *echo.Context) error {
	var req struct {
		UUIDs     []string `json:"uuids"`
		Authority string   `json:"authority"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.UserAdmin.SetUsersAuthority(req.UUIDs, req.Authority); err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) SetManagementUsersSystemRole(c *echo.Context) error {
	var req struct {
		UUIDs      []string `json:"uuids"`
		SystemRole string   `json:"systemRole"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.UserAdmin.SetUsersSystemRole(req.UUIDs, req.SystemRole); err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) DeleteManagementUserIcon(c *echo.Context) error {
	if err := h.deps.Management.UserAdmin.RejectDeletedUserByUUID(c.Param("uuid")); err != nil {
		if err == gorm.ErrRecordNotFound {
			return writeAPIError(c, http.StatusNotFound, MsgNotFound)
		}
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	userID, err := h.deps.Management.OrgAdmin.ResolveUserID(c.Param("uuid"))
	if respErr := managementUUIDResolveError(c, err); respErr != nil {
		return respErr
	}
	if err := h.deps.SettingRm.RemoveIconByUserID(userID); err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) ListOrgTree(c *echo.Context) error {
	payload, err := h.loadStableMaster(c, masterOrgKeys(), func() (any, error) {
		return h.deps.Management.OrgAdmin.ListTree()
	})
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, payload)
}

func (h *Handler) MoveOrgOrder(c *echo.Context) error {
	var req org_admin_usecase.MoveOrgOrderInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.OrgAdmin.MoveOrder(req); err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) CreateDepartment(c *echo.Context) error {
	var req org_admin_usecase.CreateDepartmentInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	dept, err := h.deps.Management.OrgAdmin.CreateDepartment(req)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusCreated, dept)
}

func (h *Handler) GetDepartmentDetail(c *echo.Context) error {
	payload, err := h.loadStableMaster(c, masterOrgKeys(), func() (any, error) {
		return h.deps.Management.OrgAdmin.GetDepartmentDetailByUUID(c.Param("uuid"))
	})
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusNotFound, err, MsgNotFound)
	}
	return c.JSON(http.StatusOK, payload)
}

func (h *Handler) GetTeamDetail(c *echo.Context) error {
	payload, err := h.loadStableMaster(c, masterOrgKeys(), func() (any, error) {
		return h.deps.Management.OrgAdmin.GetTeamDetailByUUID(c.Param("uuid"))
	})
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusNotFound, err, MsgNotFound)
	}
	return c.JSON(http.StatusOK, payload)
}

func (h *Handler) UpdateDepartment(c *echo.Context) error {
	var req org_admin_usecase.UpdateDepartmentInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.OrgAdmin.UpdateDepartmentByUUID(c.Param("uuid"), req); err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) UpdateTeam(c *echo.Context) error {
	var req org_admin_usecase.UpdateTeamInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.OrgAdmin.UpdateTeamByUUID(c.Param("uuid"), req); err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) DeleteDepartment(c *echo.Context) error {
	if err := h.deps.Management.OrgAdmin.DeleteDepartmentByUUID(c.Param("uuid")); err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) CreateTeam(c *echo.Context) error {
	var req org_admin_usecase.CreateTeamInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	team, err := h.deps.Management.OrgAdmin.CreateTeam(req)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusCreated, team)
}

func (h *Handler) ListRoles(c *echo.Context) error {
	payload, err := h.loadStableMaster(c, []valueobject.TableTokenKey{valueobject.RolesToken}, func() (any, error) {
		roles, listErr := h.deps.Management.RoleAdmin.List()
		if listErr != nil {
			return nil, listErr
		}
		out := make([]map[string]any, len(roles))
		for idx, r := range roles {
			out[idx] = map[string]any{"uuid": r.UUID, "name": r.Name}
		}
		return out, nil
	})
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, payload)
}

func (h *Handler) CreateRole(c *echo.Context) error {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	role, err := h.deps.Management.RoleAdmin.Create(req.Name)
	if err != nil {
		if errors.Is(err, role_admin_usecase.ErrRoleNameEmpty) || errors.Is(err, role_admin_usecase.ErrRoleNameInUse) {
			return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
		}
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusCreated, map[string]any{"uuid": role.UUID, "name": role.Name})
}

func (h *Handler) UpdateRole(c *echo.Context) error {
	roleUUID, parseErr := uuid.Parse(c.Param("uuid"))
	if parseErr != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	role, err := h.deps.Management.RoleAdmin.Update(roleUUID, req.Name)
	if respErr := roleAdminError(c, err); respErr != nil {
		return respErr
	}
	return c.JSON(http.StatusOK, map[string]any{"uuid": role.UUID, "name": role.Name})
}

func (h *Handler) DeleteRole(c *echo.Context) error {
	roleUUID, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	if err := h.deps.Management.RoleAdmin.DeleteByUUID(roleUUID); err != nil {
		return roleAdminError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func roleAdminError(c *echo.Context, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return writeAPIError(c, http.StatusNotFound, MsgNotFound)
	}
	if errors.Is(err, role_admin_usecase.ErrRoleNameEmpty) ||
		errors.Is(err, role_admin_usecase.ErrRoleNameInUse) ||
		errors.Is(err, role_admin_usecase.ErrRoleHasMembers) {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
}

func (h *Handler) DeleteTeam(c *echo.Context) error {
	if err := h.deps.Management.OrgAdmin.DeleteTeamByUUID(c.Param("uuid")); err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) GetRemindSettings(c *echo.Context) error {
	payload, err := h.loadStableMaster(c, []valueobject.TableTokenKey{valueobject.SystemSettingsToken}, func() (any, error) {
		return h.deps.Management.RemindSettings.Get()
	})
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, payload)
}

func (h *Handler) UpdateRemindSettings(c *echo.Context) error {
	var req remind_settings_usecase.UpdateRemindInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.RemindSettings.Update(req); err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) GetLineWorksMessages(c *echo.Context) error {
	payload, err := h.loadStableMaster(c, []valueobject.TableTokenKey{valueobject.LineWorksMessageSettingsToken}, func() (any, error) {
		messages, listErr := h.deps.Management.LineWorksMessages.List()
		if listErr != nil {
			return nil, listErr
		}
		return map[string]any{"messages": messages}, nil
	})
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, payload)
}

func (h *Handler) PreviewLineWorksMessage(c *echo.Context) error {
	var req lineworks_usecase.LineWorksMessagePreviewInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	res, err := h.deps.Lineworks.PreviewMessage(req)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusOK, res)
}

func (h *Handler) UpdateLineWorksMessages(c *echo.Context) error {
	claims := authctx.Claims(c)
	var req line_works_messages_usecase.UpdateLineWorksMessagesInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.LineWorksMessages.Update(claims.UserID, req); err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) ListPeriodicMeetingIgnores(c *echo.Context) error {
	rows, err := h.deps.Management.PeriodicMeetingIgnore.List()
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": rows})
}

func (h *Handler) CreatePeriodicMeetingIgnore(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req periodic_meeting_ignore_usecase.CreateIgnoreSettingInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	row, err := h.deps.Management.PeriodicMeetingIgnore.Create(claims.UserID, req)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusCreated, row)
}

func (h *Handler) DeletePeriodicMeetingIgnore(c *echo.Context) error {
	id, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	if err := h.deps.Management.PeriodicMeetingIgnore.DeleteByUUID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return writeAPIError(c, http.StatusNotFound, MsgNotFound)
		}
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) ListManagementOptions(c *echo.Context) error {
	_ = authctx.Claims(c)
	keys := []valueobject.TableTokenKey{valueobject.DepartmentsToken, valueobject.DepartmentHierarchiesToken, valueobject.TeamsToken, valueobject.RolesToken}
	payload, err := h.loadStableMaster(c, keys, func() (any, error) {
		depts, deptErr := h.deps.Management.OrgAdmin.ListDepartmentOptions()
		if deptErr != nil {
			return nil, deptErr
		}
		teams, teamErr := h.deps.Management.OrgAdmin.ListTeamOptions()
		if teamErr != nil {
			return nil, teamErr
		}
		roles, roleErr := h.deps.Management.RoleAdmin.List()
		if roleErr != nil {
			return nil, roleErr
		}
		roleOpts := make([]map[string]any, len(roles))
		for idx, r := range roles {
			roleOpts[idx] = map[string]any{"uuid": r.UUID, "name": r.Name}
		}
		return map[string]any{
			"departments": depts,
			"teams":       teams,
			"roles":       roleOpts,
		}, nil
	})
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, payload)
}
