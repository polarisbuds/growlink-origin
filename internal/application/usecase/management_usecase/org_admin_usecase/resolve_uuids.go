package org_admin_usecase

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// resolveDepartmentUUIDs は UUID 一覧を、小文字化・重複除去したうえで部署ID一覧に変換する。
// 戻り値は入力の順序を保ち、見つからなかった UUID は含めない。
func (uc *OrgAdmin) resolveDepartmentUUIDs(uuids []string) ([]uint, error) {
	if uuids == nil {
		return nil, nil
	}
	uniqueUUIDs := make([]string, len(uuids))
	seen := make(map[string]struct{}, len(uuids))
	var uniqueCount int
	for _, raw := range uuids {
		u := strings.ToLower(raw)
		if _, ok := seen[u]; ok {
			continue
		}
		seen[u] = struct{}{}
		uniqueUUIDs[uniqueCount] = u
		uniqueCount++
	}
	uniqueUUIDs = uniqueUUIDs[:uniqueCount]

	depts, err := uc.deptRepo.GetByUUIDs(uniqueUUIDs)
	if err != nil {
		return nil, err
	}
	idByUUID := make(map[string]uint, len(depts))
	for _, dept := range depts {
		idByUUID[dept.UUID.String()] = dept.ID
	}

	found := 0
	for _, u := range uniqueUUIDs {
		if _, ok := idByUUID[u]; ok {
			found++
		}
	}
	out := make([]uint, found)
	var idx int
	for _, u := range uniqueUUIDs {
		id, ok := idByUUID[u]
		if !ok {
			continue
		}
		out[idx] = id
		idx++
	}
	return out, nil
}

func (uc *OrgAdmin) resolveUserUUIDs(uuids []string) ([]uint, error) {
	if uuids == nil {
		return nil, nil
	}
	uniqueUUIDs := make([]string, len(uuids))
	seen := make(map[string]struct{}, len(uuids))
	var uniqueCount int
	for _, raw := range uuids {
		u := strings.ToLower(raw)
		if _, ok := seen[u]; ok {
			continue
		}
		seen[u] = struct{}{}
		uniqueUUIDs[uniqueCount] = u
		uniqueCount++
	}
	uniqueUUIDs = uniqueUUIDs[:uniqueCount]

	users, err := uc.userRepo.GetByUUIDs(uniqueUUIDs)
	if err != nil {
		return nil, fmt.Errorf("invalid user uuid: %w", err)
	}
	idByUUID := make(map[string]uint, len(users))
	for _, user := range users {
		idByUUID[user.UUID.String()] = user.ID
	}

	out := make([]uint, len(uniqueUUIDs))
	for idx, u := range uniqueUUIDs {
		id, ok := idByUUID[u]
		if !ok {
			return nil, fmt.Errorf("ユーザが見つかりません: %s", u)
		}
		out[idx] = id
	}
	return out, nil
}

func (uc *OrgAdmin) resolveUserUUIDOptional(s string) (uint, error) {
	if s == "" {
		return 0, nil
	}
	parsed, err := uuid.Parse(s)
	if err != nil {
		return 0, fmt.Errorf("invalid user uuid")
	}
	user, err := uc.userRepo.GetByUUID(parsed)
	if err != nil {
		return 0, fmt.Errorf("ユーザが見つかりません")
	}
	return user.ID, nil
}

func (uc *OrgAdmin) resolveDepartmentUUIDOptional(s string) (uint, error) {
	if s == "" {
		return 0, nil
	}
	parsed, err := uuid.Parse(s)
	if err != nil {
		return 0, fmt.Errorf("invalid department uuid")
	}
	dept, err := uc.deptRepo.GetByUUID(parsed)
	if err != nil {
		return 0, fmt.Errorf("部署が見つかりません")
	}
	return dept.ID, nil
}

func (uc *OrgAdmin) userUUIDByID(id uint) (string, error) {
	user, err := uc.userRepo.GetByID(id)
	if err != nil {
		return "", err
	}
	return user.UUID.String(), err
}

func (uc *OrgAdmin) userUUIDByIDs(ids ...uint) ([]string, error) {
	searchIDs := []uint{}
	for _, id := range ids {
		if id != 0 {
			searchIDs = append(searchIDs, id)
		}
	}
	users, err := uc.userRepo.GetByIDs(searchIDs)
	if err != nil {
		return nil, err
	}

	result := []string{}
	for _, user := range users {
		result = append(result, user.UUID.String())
	}

	return result, nil
}

func (uc *OrgAdmin) departmentUUIDByID(id uint) (string, error) {
	if id == 0 {
		return "", errors.New("cannot be specified to 0.")
	}
	dept, err := uc.deptRepo.GetByID(id)
	if err != nil {
		return "", err
	}
	return dept.UUID.String(), nil
}

func (uc *OrgAdmin) departmentUUIDByIDs(ids ...uint) ([]string, error) {
	searchIDs := []uint{}
	for _, id := range ids {
		if id != 0 {
			searchIDs = append(searchIDs, id)
		}
	}
	depts, err := uc.deptRepo.GetByIDs(searchIDs)
	if err != nil {
		return nil, err
	}

	result := []string{}
	for _, dept := range depts {
		result = append(result, dept.UUID.String())
	}

	return result, nil
}

func (uc *OrgAdmin) teamUUIDByID(id uint) (string, error) {
	if id == 0 {
		return "", errors.New("cannot be specified to 0.")
	}
	team, err := uc.teamRepo.GetByID(id)
	if err != nil {
		return "", err
	}
	return team.UUID.String(), nil
}
