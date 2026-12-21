package progress_mng_usecase

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"log/slog"
	"slices"
	"strconv"

	outputmodel "growlink/internal/application/model/output_model"
	"growlink/internal/domain/entity"
	"growlink/internal/domain/valueobject"
	logutils "growlink/internal/shared/logUtils"

	"golang.org/x/sync/errgroup"
)

type deptProgressStats struct {
	userCount      int
	pairCount      int
	donePairCount  int
	notDoneCount   int
	submittedCount int
	doneCount      int
}

func (uc *ProgressViewer) visibleUserIDs(filter ProgressFilter) (map[uint]bool, error) {
	if uc.fullAccess(filter.SystemRole) {
		return nil, nil
	}
	visible, err := uc.visibleMenteeIDs(filter)
	if err != nil {
		return nil, err
	}
	if visible == nil {
		return nil, nil
	}
	if len(visible) == 0 && filter.ViewerID > 0 {
		return map[uint]bool{filter.ViewerID: true}, nil
	}
	return visible, nil
}

func intersectUsers(users map[uint]struct{}, visible map[uint]bool) map[uint]struct{} {
	if visible == nil {
		return users
	}
	out := map[uint]struct{}{}
	for id := range users {
		if visible[id] {
			out[id] = struct{}{}
		}
	}
	return out
}

func descendantDepartmentIDsLocal(rootIDs []uint, hierarchies []entity.DepartmentHierarchy) []uint {
	children := map[uint][]uint{}
	for _, hierarchy := range hierarchies {
		children[hierarchy.ParentDepartmentID] = append(children[hierarchy.ParentDepartmentID], hierarchy.ChildDepartmentID)
	}
	seen := map[uint]bool{}
	var walk func(uint)
	walk = func(id uint) {
		if seen[id] {
			return
		}
		seen[id] = true
		for _, childID := range children[id] {
			walk(childID)
		}
	}
	for _, rootID := range rootIDs {
		walk(rootID)
	}
	ids := make([]uint, len(seen))
	var idx int
	for id := range seen {
		ids[idx] = id
		idx++
	}
	return ids
}

func chosenParentByChild(hierarchies []entity.DepartmentHierarchy) map[uint]uint {
	out := map[uint]uint{}
	for _, h := range hierarchies {
		childID := h.ChildDepartmentID
		parentID := h.ParentDepartmentID
		if existing, ok := out[childID]; !ok || parentID < existing {
			out[childID] = parentID
		}
	}
	return out
}

func departmentDisplayOrder(depts []entity.Department, parentByChild map[uint]uint) ([]entity.Department, []int) {
	byID := map[uint]entity.Department{}
	for _, d := range depts {
		byID[d.ID] = d
	}
	childIDs := map[uint]bool{}
	for childID := range parentByChild {
		childIDs[childID] = true
	}
	var roots []entity.Department
	for _, d := range depts {
		if !childIDs[d.ID] {
			roots = append(roots, d)
		}
	}
	slices.SortFunc(roots, func(a, b entity.Department) int {
		if a.Name < b.Name {
			return -1
		}
		if a.Name > b.Name {
			return 1
		}
		return 0
	})

	children := map[uint][]uint{}
	for childID, parentID := range parentByChild {
		children[parentID] = append(children[parentID], childID)
	}
	for parentID := range children {
		slices.SortFunc(children[parentID], func(a, b uint) int {
			na, nb := byID[a].Name, byID[b].Name
			if na < nb {
				return -1
			}
			if na > nb {
				return 1
			}
			return 0
		})
	}

	var ordered []entity.Department
	var depths []int
	var walk func(deptID uint, depth int)
	walk = func(deptID uint, depth int) {
		d, ok := byID[deptID]
		if !ok {
			return
		}
		ordered = append(ordered, d)
		depths = append(depths, depth)
		for _, childID := range children[deptID] {
			walk(childID, depth+1)
		}
	}
	for _, root := range roots {
		walk(root.ID, 0)
	}
	return ordered, depths
}

func usersInDepartmentSubtree(
	deptID uint,
	hierarchies []entity.DepartmentHierarchy,
	membersByDept map[uint][]entity.DepartmentMember,
	teamsByDept map[uint][]entity.Team,
	teamMembersByTeam map[uint][]entity.TeamMember,
) map[uint]struct{} {
	subtree := descendantDepartmentIDsLocal([]uint{deptID}, hierarchies)
	users := map[uint]struct{}{}
	for _, id := range subtree {
		for _, m := range membersByDept[id] {
			if m.UserID > 0 {
				users[m.UserID] = struct{}{}
			}
		}
		for _, team := range teamsByDept[id] {
			for _, tm := range teamMembersByTeam[team.ID] {
				if tm.MemberID > 0 {
					users[tm.MemberID] = struct{}{}
				}
			}
		}
	}
	return users
}

func allAffiliatedUserIDs(
	members []entity.DepartmentMember,
	teamMembers []entity.TeamMember,
) map[uint]struct{} {
	users := map[uint]struct{}{}
	for _, m := range members {
		if m.UserID > 0 {
			users[m.UserID] = struct{}{}
		}
	}
	for _, tm := range teamMembers {
		if tm.MemberID > 0 {
			users[tm.MemberID] = struct{}{}
		}
	}
	return users
}

func meetingInDateRange(m entity.Meeting, filter ProgressFilter) bool {
	if filter.From != nil && m.ImplementedAt != nil && m.ImplementedAt.Before(*filter.From) {
		return false
	}
	if filter.To != nil && m.ImplementedAt != nil && m.ImplementedAt.After(*filter.To) {
		return false
	}
	return true
}

func pairingIDsInScope(pairings []entity.Pairing, menteeInSet map[uint]bool) map[uint]bool {
	ids := map[uint]bool{}
	for i := range pairings {
		p := pairings[i]
		if menteeInSet[p.MenteeID] {
			ids[p.ID] = true
		}
	}
	return ids
}

func countDonePairs(
	meetings []entity.Meeting,
	menteeInSet map[uint]bool,
	scopePairingIDs map[uint]bool,
	filter ProgressFilter,
) int {
	seen := map[uint]bool{}
	for i := range meetings {
		m := meetings[i]
		if m.Status != valueobject.MeetingStatusDone || !meetingInDateRange(m, filter) {
			continue
		}
		menteeID := uint(0)
		if m.Pairing != nil {
			menteeID = m.Pairing.MenteeID
		}
		if menteeID == 0 || !menteeInSet[menteeID] {
			continue
		}
		pairingID := m.PairingID
		if pairingID == 0 && m.Pairing != nil {
			pairingID = m.Pairing.ID
		}
		if pairingID == 0 || !scopePairingIDs[pairingID] {
			continue
		}
		seen[pairingID] = true
	}
	return len(seen)
}

func statsForUsers(
	userIDs map[uint]struct{},
	pairings []entity.Pairing,
	meetings []entity.Meeting,
	filter ProgressFilter,
) deptProgressStats {
	menteeInSet := map[uint]bool{}
	for id := range userIDs {
		menteeInSet[id] = true
	}
	pairCount := 0
	for _, p := range pairings {
		if menteeInSet[p.MenteeID] {
			pairCount++
		}
	}
	var notDone, submitted, done int
	for _, m := range meetings {
		if !meetingInDateRange(m, filter) {
			continue
		}
		menteeID := uint(0)
		if m.Pairing != nil {
			menteeID = m.Pairing.MenteeID
		}
		if menteeID == 0 || !menteeInSet[menteeID] {
			continue
		}
		switch m.Status {
		case valueobject.MeetingStatusPending, valueobject.MeetingStatusDraft:
			notDone++
		case valueobject.MeetingStatusSubmitted:
			submitted++
		case valueobject.MeetingStatusDone:
			done++
		}
	}
	scopePairings := pairingIDsInScope(pairings, menteeInSet)
	donePairs := countDonePairs(meetings, menteeInSet, scopePairings, filter)
	return deptProgressStats{
		userCount:      len(userIDs),
		pairCount:      pairCount,
		donePairCount:  donePairs,
		notDoneCount:   notDone,
		submittedCount: submitted,
		doneCount:      done,
	}
}

func progressPercents(s deptProgressStats) (subPct, donePct, pairDonePct, planDonePct float64) {
	meetingDen := s.notDoneCount + s.submittedCount + s.doneCount
	if meetingDen > 0 {
		subPct = float64(s.submittedCount) / float64(meetingDen) * 100
		planDonePct = float64(s.doneCount) / float64(meetingDen) * 100
	}
	if s.pairCount > 0 {
		donePct = float64(s.doneCount) / float64(s.pairCount) * 100
		pairDonePct = float64(s.donePairCount) / float64(s.pairCount) * 100
	}
	return subPct, donePct, pairDonePct, planDonePct
}

func rowFromStats(name, uuid string, depth int, isTotal bool, s deptProgressStats, teams []outputmodel.ProgressTeamRowOutput) outputmodel.ProgressDepartmentRowOutput {
	subPct, donePct, pairDonePct, planDonePct := progressPercents(s)
	if teams == nil {
		teams = []outputmodel.ProgressTeamRowOutput{}
	}
	return outputmodel.ProgressDepartmentRowOutput{
		UUID:             uuid,
		Name:             name,
		Depth:            depth,
		IsTotal:          isTotal,
		UserCount:        s.userCount,
		PairCount:        s.pairCount,
		NotDoneCount:     s.notDoneCount,
		SubmittedCount:   s.submittedCount,
		SubmittedPercent: subPct,
		DoneCount:        s.doneCount,
		DonePercent:      donePct,
		PairDonePercent:  pairDonePct,
		PlanDonePercent:  planDonePct,
		Teams:            teams,
	}
}

func usersInTeam(teamID uint, teamMembersByTeam map[uint][]entity.TeamMember) map[uint]struct{} {
	users := map[uint]struct{}{}
	for _, tm := range teamMembersByTeam[teamID] {
		if tm.MemberID > 0 {
			users[tm.MemberID] = struct{}{}
		}
	}
	return users
}

func teamRowFromStats(team entity.Team, departmentUUID string, s deptProgressStats) outputmodel.ProgressTeamRowOutput {
	subPct, donePct, pairDonePct, planDonePct := progressPercents(s)
	deptUUIDs := []string{}
	if departmentUUID != "" {
		deptUUIDs = []string{departmentUUID}
	}
	return outputmodel.ProgressTeamRowOutput{
		UUID:             team.UUID.String(),
		Name:             team.Name,
		Depth:            0,
		IsTotal:          false,
		UserCount:        s.userCount,
		PairCount:        s.pairCount,
		NotDoneCount:     s.notDoneCount,
		SubmittedCount:   s.submittedCount,
		SubmittedPercent: subPct,
		DoneCount:        s.doneCount,
		DonePercent:      donePct,
		PairDonePercent:  pairDonePct,
		PlanDonePercent:  planDonePct,
		DepartmentUUIDs:  deptUUIDs,
	}
}

func buildTeamRowsForDepartment(
	dept entity.Department,
	deptTeams []entity.Team,
	visible map[uint]bool,
	teamMembersByTeam map[uint][]entity.TeamMember,
	pairings []entity.Pairing,
	meetings []entity.Meeting,
	filter ProgressFilter,
) []outputmodel.ProgressTeamRowOutput {
	sorted := append([]entity.Team(nil), deptTeams...)
	slices.SortFunc(sorted, func(a, b entity.Team) int {
		if a.Name < b.Name {
			return -1
		}
		if a.Name > b.Name {
			return 1
		}
		return 0
	})
	out := make([]outputmodel.ProgressTeamRowOutput, 0, len(sorted))
	deptUUID := dept.UUID.String()
	for _, team := range sorted {
		users := intersectUsers(usersInTeam(team.ID, teamMembersByTeam), visible)
		if len(users) == 0 {
			continue
		}
		stats := statsForUsers(users, pairings, meetings, filter)
		out = append(out, teamRowFromStats(team, deptUUID, stats))
	}
	return out
}

func (uc *ProgressViewer) DepartmentTable(filter ProgressFilter) (ret0 *outputmodel.ProgressDepartmentTableOutput, err error) {
	const op = "progress_mng_usecase.DepartmentTable"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(filter.ViewerID)),
	)
	defer func() {
		done(err)
	}()
	if uc.deptRepo == nil || uc.hierarchyRepo == nil || uc.deptMemberRepo == nil ||
		uc.teamRepo == nil || uc.teamMemberRepo == nil || uc.pairingRepo == nil {
		return nil, fmt.Errorf("部署進捗の集計に必要なリポジトリが設定されていません")
	}

	group, _ := errgroup.WithContext(context.Background())
	visible := map[uint]bool{}
	var (
		depts       []entity.Department
		hierarchies []entity.DepartmentHierarchy
		teams       []entity.Team
		pairings    []entity.Pairing
		meetings    []entity.Meeting
	)

	group.Go(func() error {
		var err error
		depts, err = uc.deptRepo.GetAll()
		if err != nil {
			return fmt.Errorf("部署情報取得に失敗しました: %w", err)
		}
		return nil
	})
	group.Go(func() error {
		var err error
		hierarchies, err = uc.hierarchyRepo.GetAll()
		if err != nil {
			return fmt.Errorf("部署階層情報取得に失敗しました: %w", err)
		}
		return nil
	})
	group.Go(func() error {
		var err error
		teams, err = uc.teamRepo.GetAll()
		if err != nil {
			return fmt.Errorf("チーム情報取得に失敗しました: %w", err)
		}
		return nil
	})
	group.Go(func() error {
		var err error
		pairings, err = uc.pairingRepo.GetAll()
		if err != nil {
			return fmt.Errorf("ペアリング情報取得に失敗しました: %w", err)
		}
		return nil
	})
	group.Go(func() error {
		var err error
		meetings, err = uc.meetingRepo.GetAll()
		if err != nil {
			return fmt.Errorf("面談一覧の取得に失敗しました: %w", err)
		}
		return nil
	})

	var deptMembers []entity.DepartmentMember
	membersByDept := map[uint][]entity.DepartmentMember{}
	group.Go(func() error {
		var err error
		deptMembers, err = uc.deptMemberRepo.GetAll()
		if err != nil {
			return err
		}
		for _, m := range deptMembers {
			membersByDept[m.DepartmentID] = append(membersByDept[m.DepartmentID], m)
		}
		return nil
	})

	var teamMembers []entity.TeamMember
	teamsByDept := map[uint][]entity.Team{}
	teamMembersByTeam := map[uint][]entity.TeamMember{}
	group.Go(func() error {
		var err error
		teamMembers, err = uc.teamMemberRepo.GetAll()
		if err != nil {
			return err
		}
		for _, tm := range teamMembers {
			teamMembersByTeam[tm.TeamID] = append(teamMembersByTeam[tm.TeamID], tm)
		}
		return nil
	})

	visible, err = uc.visibleUserIDs(filter)
	if err != nil {
		return nil, fmt.Errorf("参照権限取得に失敗しました: %w", err)
	}

	if err := group.Wait(); err != nil {
		return nil, err
	}

	for _, t := range teams {
		teamsByDept[t.DepartmentID] = append(teamsByDept[t.DepartmentID], t)
	}

	affiliated := allAffiliatedUserIDs(deptMembers, teamMembers)
	totalUsers := intersectUsers(affiliated, visible)
	rows := make([]outputmodel.ProgressDepartmentRowOutput, 0, len(depts)+1)

	if len(totalUsers) > 0 || visible == nil {
		totalStats := statsForUsers(totalUsers, pairings, meetings, filter)
		rows = append(rows, rowFromStats("合計", "", 0, true, totalStats, []outputmodel.ProgressTeamRowOutput{}))
	}

	parentByChild := chosenParentByChild(hierarchies)
	ordered, depths := departmentDisplayOrder(depts, parentByChild)
	for i, dept := range ordered {
		rawUsers := usersInDepartmentSubtree(
			dept.ID,
			hierarchies,
			membersByDept,
			teamsByDept,
			teamMembersByTeam,
		)
		users := intersectUsers(rawUsers, visible)
		if len(users) == 0 {
			continue
		}
		stats := statsForUsers(users, pairings, meetings, filter)
		teamRows := buildTeamRowsForDepartment(
			dept,
			teamsByDept[dept.ID],
			visible,
			teamMembersByTeam,
			pairings,
			meetings,
			filter,
		)
		rows = append(rows, rowFromStats(dept.Name, dept.UUID.String(), depths[i], false, stats, teamRows))
	}

	return &outputmodel.ProgressDepartmentTableOutput{Rows: rows}, nil
}

func (uc *ProgressViewer) Download(filter ProgressFilter) ([]byte, error) {
	progressTable, err := uc.DepartmentTable(filter)
	if err != nil {
		return nil, fmt.Errorf("進捗のダウンロードに失敗しました: %w", err)
	}

	resultBuff := bytes.NewBuffer([]byte{})
	csvWriter := csv.NewWriter(resultBuff)
	csvWriter.Write([]string{"部署", "ユーザ数", "ペア数", "未実施[件]", "提出済み[件]", "完了[件]", "実施率", "計画消化率"})

	type csvRow struct {
		name                                    string
		users, pairs, notDones, submitts, dones int
		pairDonePercent, planDonePercent        float64
	}

	strRow := make([]string, 8)
	write := func(row csvRow) error {
		strRow[0] = row.name
		strRow[1] = strconv.Itoa(row.users)
		strRow[2] = strconv.Itoa(row.pairs)
		strRow[3] = strconv.Itoa(row.notDones)
		strRow[4] = strconv.Itoa(row.submitts)
		strRow[5] = strconv.Itoa(row.dones)
		strRow[6] = strconv.FormatFloat(row.pairDonePercent/100, 'f', 4, 64)
		strRow[7] = strconv.FormatFloat(row.planDonePercent/100, 'f', 4, 64)

		if err := csvWriter.Write(strRow); err != nil {
			return err
		}
		return nil
	}

	for _, row := range progressTable.Rows[1:] {
		if err := write(csvRow{
			name:            row.Name,
			users:           row.UserCount,
			pairs:           row.PairCount,
			notDones:        row.NotDoneCount,
			submitts:        row.SubmittedCount,
			dones:           row.DoneCount,
			pairDonePercent: row.PairDonePercent,
			planDonePercent: row.PlanDonePercent,
		}); err != nil {
			return nil, fmt.Errorf("CSVバッファへの書き込みに失敗しました: %w", err)
		}

		for _, teamRow := range row.Teams {
			if err := write(csvRow{
				name:            teamRow.Name,
				users:           teamRow.UserCount,
				pairs:           teamRow.PairCount,
				notDones:        teamRow.NotDoneCount,
				submitts:        teamRow.SubmittedCount,
				dones:           teamRow.DoneCount,
				pairDonePercent: teamRow.PairDonePercent,
				planDonePercent: teamRow.PlanDonePercent,
			}); err != nil {
				return nil, fmt.Errorf("CSVバッファへの書き込みに失敗しました: %w", err)
			}
		}
	}

	totalRow := progressTable.Rows[0]
	if err := write(csvRow{
		name:            totalRow.Name,
		users:           totalRow.UserCount,
		pairs:           totalRow.PairCount,
		notDones:        totalRow.NotDoneCount,
		submitts:        totalRow.SubmittedCount,
		dones:           totalRow.DoneCount,
		pairDonePercent: totalRow.PairDonePercent,
		planDonePercent: totalRow.PlanDonePercent,
	}); err != nil {
		return nil, fmt.Errorf("CSVバッファへの書き込みに失敗しました: %w", err)
	}

	csvWriter.Flush()
	if err := csvWriter.Error(); err != nil {
		return nil, fmt.Errorf("CSVの書き込みに失敗しました: %w", err)
	}
	return resultBuff.Bytes(), nil
}
