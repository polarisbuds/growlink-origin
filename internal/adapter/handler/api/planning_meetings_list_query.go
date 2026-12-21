package api

import (
	"fmt"
	"strconv"
	"strings"

	"growlink/internal/application/usecase/planning_usecase"
	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

func splitCommaUUIDs(s string) ([]uuid.UUID, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	out := make([]uuid.UUID, len(parts))
	for idx, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		id, err := uuid.Parse(p)
		if err != nil {
			return nil, fmt.Errorf("指定が間違っています")
		}
		out[idx] = id
	}
	return out, nil
}

func parsePlanningMeetingsListQuery(c *echo.Context) (planning_usecase.PlanningMeetingsListFilter, int, bool, error) {
	filter := planning_usecase.PlanningMeetingsListFilter{}

	dir := strings.TrimSpace(c.QueryParam("dir"))
	dirDesc := true
	switch dir {
	case "", "desc":
		dirDesc = true
	case "asc":
		dirDesc = false
	default:
		return filter, 0, false, fmt.Errorf("並び順の指定が間違っています")
	}

	page := 1
	if ps := strings.TrimSpace(c.QueryParam("page")); ps != "" {
		p, err := strconv.Atoi(ps)
		if err != nil || p < 1 {
			return filter, 0, false, fmt.Errorf("ページ指定が間違っています")
		}
		page = p
	}

	var err error
	filter.MentorUUIDs, err = splitCommaUUIDs(c.QueryParam("mentorUuids"))
	if err != nil {
		return filter, 0, false, err
	}
	filter.MenteeUUIDs, err = splitCommaUUIDs(c.QueryParam("menteeUuids"))
	if err != nil {
		return filter, 0, false, err
	}
	filter.DepartmentUUIDs, err = splitCommaUUIDs(c.QueryParam("departmentUuids"))
	if err != nil {
		return filter, 0, false, err
	}

	if st := strings.TrimSpace(c.QueryParam("status")); st != "" {
		n, err := strconv.Atoi(st)
		if err != nil || n < 1 || n > 4 {
			return filter, 0, false, fmt.Errorf("ステータスの指定が間違っています")
		}
		status := valueobject.MeetingStatus(n)
		filter.Status = &status
	}

	fromStr := strings.TrimSpace(c.QueryParam("from"))
	toStr := strings.TrimSpace(c.QueryParam("to"))
	if fromStr != "" {
		from, err := planning_usecase.JSTDayStart(fromStr)
		if err != nil {
			return filter, 0, false, fmt.Errorf("開始日が間違っています")
		}
		filter.From = &from
	}
	if toStr != "" {
		to, err := planning_usecase.JSTDayEnd(toStr)
		if err != nil {
			return filter, 0, false, fmt.Errorf("終了日が間違っています")
		}
		filter.To = &to
	}
	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		filter.DateRangeEmpty = true
	}

	if del := strings.TrimSpace(c.QueryParam("deleted")); del != "" {
		switch del {
		case "1", "true":
			filter.IncludeDeleted = true
		case "0", "false":
			filter.IncludeDeleted = false
		default:
			return filter, 0, false, fmt.Errorf("削除条件の指定が間違っています")
		}
	}

	return filter, page, dirDesc, nil
}
