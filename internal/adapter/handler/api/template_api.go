package api

import (
	"errors"
	"growlink/internal/adapter/handler/authctx"
	inputmodel "growlink/internal/application/model/input_model"
	template_mng_usecase "growlink/internal/application/usecase/management_usecase/template_management_usecase"
	"growlink/internal/domain/valueobject"
	"net/http"

	"github.com/labstack/echo/v5"
)

func (h *Handler) ListTemplates(c *echo.Context) error {
	payload, err := h.loadStableMaster(c, []valueobject.TableTokenKey{valueobject.TemplatesToken}, func() (any, error) {
		return h.deps.Management.Template.ListTemplate()
	})
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, payload)
}

func (h *Handler) GetTemplate(c *echo.Context) error {
	payload, err := h.loadStableMaster(c, []valueobject.TableTokenKey{valueobject.TemplatesToken}, func() (any, error) {
		return h.deps.Management.Template.GetTemplateByParam(c.Param("uuid"))
	})
	if err != nil {
		return writeAPIError(c, http.StatusNotFound, MsgNotFound)
	}
	return c.JSON(http.StatusOK, payload)
}

func (h *Handler) CreateTemplate(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req inputmodel.TemplateInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.TemplateCreator.CreateTemplate(req, claims.UserID); err != nil {
		if errors.Is(err, template_mng_usecase.ErrInvalidTemplateInput) {
			return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
		}
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) UpdateTemplate(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req inputmodel.TemplateInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.TemplateUpdater.UpdateTemplateByParam(c.Param("uuid"), req); err != nil {
		if errors.Is(err, template_mng_usecase.ErrInvalidTemplateInput) {
			return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
		}
		if errors.Is(err, template_mng_usecase.ErrTemplateLocked) {
			return writeAPIErrorFromErr(c, http.StatusForbidden, err, MsgForbidden)
		}
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) CopyTemplate(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req struct {
		Title string `json:"title"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.TemplateCopier.CopyTemplateByParam(c.Param("uuid"), req.Title, claims.UserID); err != nil {
		if errors.Is(err, template_mng_usecase.ErrInvalidTemplateInput) {
			return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
		}
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	_ = claims
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) DeleteTemplate(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	actor := template_mng_usecase.TemplateActor{
		UserID:     claims.UserID,
		SystemRole: claims.SystemRole,
	}
	if err := h.deps.Management.TemplateDeleter.DeleteTemplateByParam(c.Param("uuid"), actor); err != nil {
		if errors.Is(err, template_mng_usecase.ErrTemplatePermissionDenied) {
			return writeAPIError(c, http.StatusForbidden, MsgForbidden)
		}
		if errors.Is(err, template_mng_usecase.ErrTemplateLocked) {
			return writeAPIErrorFromErr(c, http.StatusForbidden, err, MsgForbidden)
		}
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) UpdateTemplateLock(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req struct {
		IsLock bool `json:"isLock"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	actor := template_mng_usecase.TemplateActor{UserID: claims.UserID, SystemRole: claims.SystemRole}
	if err := h.deps.Management.TemplateUpdater.UpdateTemplateLockByParam(c.Param("uuid"), actor, req.IsLock); err != nil {
		if errors.Is(err, template_mng_usecase.ErrTemplatePermissionDenied) {
			return writeAPIErrorFromErr(c, http.StatusForbidden, err, MsgForbidden)
		}
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) UpdateTemplateDefault(c *echo.Context) error {
	var req struct {
		IsDefault bool `json:"isDefault"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.TemplateUpdater.UpdateTemplateDefaultByParam(c.Param("uuid"), req.IsDefault); err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}
