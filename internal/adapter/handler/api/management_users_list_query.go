package api

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type managementUsersListQuery struct {
	Text            string
	DepartmentUUIDs []uuid.UUID
	AccountStatus   string
	Page            int
	All             bool
	Size            int
}

func parseManagementUsersListQuery(c *echo.Context) (managementUsersListQuery, error) {
	q := managementUsersListQuery{Page: 1}
	q.Text = strings.TrimSpace(c.QueryParam("text"))
	q.AccountStatus = strings.TrimSpace(c.QueryParam("accountStatus"))
	if q.AccountStatus != "" && q.AccountStatus != "all" && q.AccountStatus != "active" && q.AccountStatus != "suspended" && q.AccountStatus != "deleted" {
		return q, fmt.Errorf("invalid account status")
	}
	q.All = strings.TrimSpace(c.QueryParam("all")) == "1"

	var err error
	q.DepartmentUUIDs, err = splitCommaUUIDs(c.QueryParam("departmentUuids"))
	if err != nil {
		return q, err
	}

	if ps := strings.TrimSpace(c.QueryParam("page")); ps != "" {
		p, err := strconv.Atoi(ps)
		if err != nil || p < 1 {
			return q, fmt.Errorf("invalid page")
		}
		q.Page = p
	}

	if size := strings.TrimSpace(c.QueryParam("pageSize")); size != "" {
		s, err := strconv.Atoi(size)
		if err != nil || s < 1 {
			return q, fmt.Errorf("invalid page size")
		}
		q.Size = s
	}

	return q, nil
}
