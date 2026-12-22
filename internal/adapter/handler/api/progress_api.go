package api

import (
	"net/http"
	"time"

	"growlink/internal/adapter/handler/authctx"
	progress_mng_usecase "growlink/internal/application/usecase/management_usecase/progress_management_usecase"

	"github.com/labstack/echo/v5"
)

func parseProgressDate(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.ParseInLocation("2006-01-02", s, time.Local)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func progressFilterFromRequest(c *echo.Context) (progress_mng_usecase.ProgressFilter, error) {
	claims := authctx.Claims(c)
	filter := progress_mng_usecase.ProgressFilter{}
	if claims != nil {
		filter.ViewerID = claims.UserID
		filter.SystemRole = claims.SystemRole
	}
	from, err := parseProgressDate(c.QueryParam("from"))
	if err != nil {
		return filter, err
	}
	to, err := parseProgressDate(c.QueryParam("to"))
	if err != nil {
		return filter, err
	}
	if to != nil {
		end := to.Add(24 * time.Hour).Add(-time.Nanosecond)
		to = &end
	}
	filter.From = from
	filter.To = to
	return filter, nil
}

func (h *Handler) ProgressSummary(c *echo.Context) error {
	filter, err := progressFilterFromRequest(c)
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgProgressDateFormat)
	}
	summary, err := h.deps.Management.Progress.Summary(filter)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "進捗の取得に失敗しました")
	}
	return c.JSON(http.StatusOK, summary)
}

func (h *Handler) ProgressDetail(c *echo.Context) error {
	targetKind := c.QueryParam("targetKind")
	if targetKind != "department" && targetKind != "team" {
		return writeAPIError(c, http.StatusBadRequest, MsgProgressTargetKind)
	}
	filter, err := progressFilterFromRequest(c)
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgProgressDateFormat)
	}
	detail, err := h.deps.Management.Progress.Detail(targetKind, c.Param("uuid"), filter)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "進捗の取得に失敗しました")
	}
	return c.JSON(http.StatusOK, detail)
}

func (h *Handler) ProgressDepartments(c *echo.Context) error {
	filter, err := progressFilterFromRequest(c)
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgProgressDateFormat)
	}
	table, err := h.deps.Management.Progress.DepartmentTable(filter)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "進捗の取得に失敗しました")
	}
	return c.JSON(http.StatusOK, table)
}

func (h *Handler) ProgressDoneTrend(c *echo.Context) error {
	filter, err := progressFilterFromRequest(c)
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgProgressDateFormat)
	}
	points, err := h.deps.Management.Progress.DoneTrendByMonth(filter)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "進捗の取得に失敗しました")
	}
	return c.JSON(http.StatusOK, points)
}

func (h *Handler) ProgressDownload(c *echo.Context) error {
	filter, err := progressFilterFromRequest(c)
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgProgressDateFormat)
	}
	csvData, err := h.deps.Management.Progress.Download(filter)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "進捗のダウンロードに失敗しました")
	}
	return c.Blob(http.StatusOK, "text/csv; charset=utf-8", csvData)
}

func (h *Handler) ProgressBreakdown(c *echo.Context) error {
	group := c.QueryParam("group")
	if group != "department" && group != "team" {
		return writeAPIError(c, http.StatusBadRequest, MsgProgressGroup)
	}
	filter, err := progressFilterFromRequest(c)
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgProgressDateFormat)
	}
	rows, err := h.deps.Management.Progress.Breakdown(group, filter)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "進捗の取得に失敗しました")
	}
	return c.JSON(http.StatusOK, rows)
}
