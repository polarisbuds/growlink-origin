package org_admin_usecase

import (
	"fmt"
	"growlink/internal/domain/entity"
	"slices"
	"strings"
)

func buildParentMaps(hierarchies []entity.DepartmentHierarchy) (parentByChild map[uint]uint, childSet map[uint]bool) {
	parentByChild = map[uint]uint{}
	childSet = map[uint]bool{}
	for _, h := range hierarchies {
		parentByChild[h.ChildDepartmentID] = h.ParentDepartmentID
		childSet[h.ChildDepartmentID] = true
	}
	return parentByChild, childSet
}

func compareDepartmentByOrder(a, b entity.Department) int {
	if a.OrderNo < b.OrderNo {
		return -1
	}
	if a.OrderNo > b.OrderNo {
		return 1
	}
	return strings.Compare(a.Name, b.Name)
}

func compareTeamByOrder(a, b entity.Team) int {
	if a.OrderNo < b.OrderNo {
		return -1
	}
	if a.OrderNo > b.OrderNo {
		return 1
	}
	return strings.Compare(a.Name, b.Name)
}

func sortDepartmentsByOrder(depts []entity.Department) {
	slices.SortFunc(depts, compareDepartmentByOrder)
}

func sortTeamsByOrder(teams []entity.Team) {
	slices.SortFunc(teams, compareTeamByOrder)
}

func orderValuesNeedRenumber(orderNos []uint) bool {
	seen := map[uint]bool{}
	for _, n := range orderNos {
		if n == 0 {
			return true
		}
		if seen[n] {
			return true
		}
		seen[n] = true
	}
	return false
}

func renumberDepartmentsInPlace(depts []entity.Department) {
	for i := range depts {
		depts[i].OrderNo = uint(i + 1)
	}
}

func renumberTeamsInPlace(teams []entity.Team) {
	for i := range teams {
		teams[i].OrderNo = uint(i + 1)
	}
}

func collectDepartmentSiblingsForParent(
	all []entity.Department,
	parentByChild map[uint]uint,
	childSet map[uint]bool,
	parentID uint,
) []entity.Department {
	siblings := make([]entity.Department, 0, len(all))
	if parentID == 0 {
		for _, d := range all {
			if !childSet[d.ID] {
				siblings = append(siblings, d)
			}
		}
		return siblings
	}
	for _, d := range all {
		if parentByChild[d.ID] == parentID {
			siblings = append(siblings, d)
		}
	}
	return siblings
}

func collectDepartmentSiblingsOf(
	all []entity.Department,
	parentByChild map[uint]uint,
	childSet map[uint]bool,
	target entity.Department,
) []entity.Department {
	if !childSet[target.ID] {
		return collectDepartmentSiblingsForParent(all, parentByChild, childSet, 0)
	}
	return collectDepartmentSiblingsForParent(all, parentByChild, childSet, parentByChild[target.ID])
}

func maxDepartmentOrderNo(siblings []entity.Department) uint {
	var max uint
	for _, d := range siblings {
		if d.OrderNo > max {
			max = d.OrderNo
		}
	}
	return max
}

func maxTeamOrderNo(teams []entity.Team) uint {
	var max uint
	for _, t := range teams {
		if t.OrderNo > max {
			max = t.OrderNo
		}
	}
	return max
}

func reorderAtIndex[T any](items []T, from, to int) ([]T, error) {
	if from < 0 || from >= len(items) || to < 0 || to >= len(items) {
		return nil, fmt.Errorf("index が範囲外です")
	}
	if from == to {
		return nil, fmt.Errorf("移動先が同じです")
	}
	item := items[from]
	out := slices.Delete(slices.Clone(items), from, from+1)
	out = slices.Insert(out, to, item)
	return out, nil
}
