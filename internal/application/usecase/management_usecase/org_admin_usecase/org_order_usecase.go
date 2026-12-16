package org_admin_usecase

import (
	"context"
	"fmt"
	"growlink/internal/domain/entity"
	logutils "growlink/internal/shared/logUtils"
	"log/slog"
	"strings"

	"github.com/google/uuid"
)

type MoveOrgOrderInput struct {
	Kind  string `json:"kind"`
	UUID  string `json:"uuid"`
	Index int    `json:"index"`
}

func (uc *OrgAdmin) MoveOrder(input MoveOrgOrderInput) (err error) {
	const op = "org_admin_usecase.MoveOrder"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.String("target_kind", input.Kind),
		slog.String("target_uuid", input.UUID),
	)
	defer func() {
		done(err)
	}()

	if input.Index < 0 {
		return fmt.Errorf("index が範囲外です")
	}
	switch strings.TrimSpace(input.Kind) {
	case "department":
		return uc.moveDepartmentOrder(input.UUID, input.Index)
	case "team":
		return uc.moveTeamOrder(input.UUID, input.Index)
	default:
		return fmt.Errorf("kind は department または team を指定してください")
	}
}

func (uc *OrgAdmin) moveDepartmentOrder(uuidStr string, newIndex int) error {
	depts, err := uc.deptRepo.GetAll()
	if err != nil {
		return err
	}
	hierarchies, err := uc.hierarchyRepo.GetAll()
	if err != nil {
		return err
	}
	parentByChild, childSet := buildParentMaps(hierarchies)
	target, ok := deptByUUID(depts, uuidStr)
	if !ok {
		return fmt.Errorf("部署が見つかりません")
	}
	siblings := collectDepartmentSiblingsOf(depts, parentByChild, childSet, target)
	sortDepartmentsByOrder(siblings)
	return uc.inTx(func(txUC *OrgAdmin) error {
		if err := txUC.ensureDepartmentOrderNos(siblings); err != nil {
			return err
		}
		return txUC.applyDepartmentSiblingOrder(siblings, uuidStr, newIndex)
	})
}

func (uc *OrgAdmin) moveTeamOrder(uuidStr string, newIndex int) error {
	rawUUID, err := uuid.Parse(uuidStr)
	if err != nil {
		return err
	}
	team, err := uc.teamRepo.GetByUUID(rawUUID)
	if err != nil {
		return err
	}
	siblings, err := uc.teamRepo.GetByDepartmentID(team.DepartmentID)
	if err != nil {
		return err
	}
	sortTeamsByOrder(siblings)
	return uc.inTx(func(txUC *OrgAdmin) error {
		if err := txUC.ensureTeamOrderNos(siblings); err != nil {
			return err
		}
		return txUC.applyTeamSiblingOrder(siblings, uuidStr, newIndex)
	})
}

func (uc *OrgAdmin) applyDepartmentSiblingOrder(siblings []entity.Department, uuidStr string, newIndex int) error {
	oldIdx, ok := deptIndexByUUID(siblings, uuidStr)
	if !ok {
		return fmt.Errorf("部署が見つかりません")
	}
	before := make(map[uint]uint, len(siblings))
	for i := range siblings {
		before[siblings[i].ID] = siblings[i].OrderNo
	}
	ordered, err := reorderAtIndex(siblings, oldIdx, newIndex)
	if err != nil {
		return err
	}
	renumberDepartmentsInPlace(ordered)
	for i := range ordered {
		if ordered[i].OrderNo == before[ordered[i].ID] {
			continue
		}
		if err := uc.deptRepo.UpdateByID(&ordered[i]); err != nil {
			return err
		}
	}
	return nil
}

func (uc *OrgAdmin) applyTeamSiblingOrder(siblings []entity.Team, uuidStr string, newIndex int) error {
	oldIdx, ok := teamIndexByUUID(siblings, uuidStr)
	if !ok {
		return fmt.Errorf("チームが見つかりません")
	}
	before := make(map[uint]uint, len(siblings))
	for i := range siblings {
		before[siblings[i].ID] = siblings[i].OrderNo
	}
	ordered, err := reorderAtIndex(siblings, oldIdx, newIndex)
	if err != nil {
		return err
	}
	renumberTeamsInPlace(ordered)
	for i := range ordered {
		if ordered[i].OrderNo == before[ordered[i].ID] {
			continue
		}
		if err := uc.teamRepo.UpdateByID(&ordered[i]); err != nil {
			return err
		}
	}
	return nil
}

func (uc *OrgAdmin) ensureDepartmentOrderNos(siblings []entity.Department) error {
	orderNos := make([]uint, len(siblings))
	for i := range siblings {
		orderNos[i] = siblings[i].OrderNo
	}
	if !orderValuesNeedRenumber(orderNos) {
		return nil
	}
	renumberDepartmentsInPlace(siblings)
	for i := range siblings {
		if err := uc.deptRepo.UpdateByID(&siblings[i]); err != nil {
			return err
		}
	}
	return nil
}

func (uc *OrgAdmin) ensureTeamOrderNos(siblings []entity.Team) error {
	orderNos := make([]uint, len(siblings))
	for i := range siblings {
		orderNos[i] = siblings[i].OrderNo
	}
	if !orderValuesNeedRenumber(orderNos) {
		return nil
	}
	renumberTeamsInPlace(siblings)
	for i := range siblings {
		if err := uc.teamRepo.UpdateByID(&siblings[i]); err != nil {
			return err
		}
	}
	return nil
}

func deptByUUID(depts []entity.Department, uuidStr string) (entity.Department, bool) {
	for _, d := range depts {
		if d.UUID.String() == uuidStr {
			return d, true
		}
	}
	return entity.Department{}, false
}

func deptIndexByUUID(depts []entity.Department, uuidStr string) (int, bool) {
	for i := range depts {
		if depts[i].UUID.String() == uuidStr {
			return i, true
		}
	}
	return -1, false
}

func teamIndexByUUID(teams []entity.Team, uuidStr string) (int, bool) {
	for i := range teams {
		if teams[i].UUID.String() == uuidStr {
			return i, true
		}
	}
	return -1, false
}
