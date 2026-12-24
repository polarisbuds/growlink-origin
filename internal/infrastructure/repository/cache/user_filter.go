package cache

import (
	"strings"

	"growlink/internal/domain/entity"
)

func filterCachedUsers(users []entity.User, textQ string, hasDepartmentFilter bool, departmentMemberUUIDs []string, suspended *bool) []entity.User {
	if hasDepartmentFilter && len(departmentMemberUUIDs) == 0 {
		return []entity.User{}
	}
	uuidSet := map[string]struct{}{}
	for _, userUUID := range departmentMemberUUIDs {
		uuidSet[userUUID] = struct{}{}
	}
	needle := strings.ToLower(strings.TrimSpace(textQ))
	out := make([]entity.User, 0, len(users))
	for idx := range users {
		user := users[idx]
		if needle != "" && !strings.Contains(user.Name, needle) && !strings.Contains(user.Email, needle) {
			continue
		}
		if len(uuidSet) > 0 {
			if _, ok := uuidSet[user.UUID.String()]; !ok {
				continue
			}
		}
		if suspended != nil && user.Suspended != *suspended {
			continue
		}
		out = append(out, user)
	}
	return out
}
