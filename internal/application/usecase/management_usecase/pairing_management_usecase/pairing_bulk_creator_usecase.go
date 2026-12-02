package pairing_mng_usecase

import (
	"fmt"
	"strings"

	inputmodel "growlink/internal/application/model/input_model"
	"growlink/internal/domain/entity"
)

type PairingBulkRowError struct {
	Index   int    `json:"index"`
	Message string `json:"message"`
}

type PairingBulkError struct {
	Rows []PairingBulkRowError
}

func (e *PairingBulkError) Error() string {
	if e == nil || len(e.Rows) == 0 {
		return "ペアの一括登録に失敗しました"
	}
	return e.Rows[0].Message
}

type bulkPairKey struct {
	mentor uint
	mentee uint
}

func (uc PairingCreator) usersByBulkUUID(groups []inputmodel.PairingBulkGroupInput) (map[string]*entity.User, error) {
	uuids := uniqueBulkUUIDs(groups)
	if len(uuids) == 0 {
		return map[string]*entity.User{}, nil
	}
	found, err := uc.userRepo.GetByUUIDs(uuids)
	if err != nil {
		return nil, fmt.Errorf("ユーザの情報取得に失敗しました: %w", err)
	}
	users := make(map[string]*entity.User, len(found))
	for i := range found {
		users[bulkUserKey(found[i].UUID.String())] = &found[i]
	}
	return users, nil
}

func (uc PairingCreator) existingBulkPairKeys(groups []inputmodel.PairingBulkGroupInput, users map[string]*entity.User) (map[bulkPairKey]struct{}, error) {
	ids := menteeIDsForBulk(groups, users)
	if len(ids) == 0 {
		return map[bulkPairKey]struct{}{}, nil
	}
	found, err := uc.pairingRepo.GetByMenteeIDs(ids)
	if err != nil {
		return nil, fmt.Errorf("ペアリングの取得に失敗しました: %w", err)
	}
	keys := make(map[bulkPairKey]struct{}, len(found))
	for i := range found {
		keys[bulkPairKey{mentor: found[i].MentorID, mentee: found[i].MenteeID}] = struct{}{}
	}
	return keys, nil
}

func uniqueBulkUUIDs(groups []inputmodel.PairingBulkGroupInput) []string {
	total := 0
	for i := range groups {
		total += 1 + len(groups[i].Mentees)
	}
	seen := make(map[string]struct{}, total)
	ids := make([]string, total)
	n := 0
	for i := range groups {
		n = putBulkUUID(ids, n, seen, groups[i].Mentor.Uuid)
		for j := range groups[i].Mentees {
			n = putBulkUUID(ids, n, seen, groups[i].Mentees[j].Uuid)
		}
	}
	return ids[:n]
}

func putBulkUUID(ids []string, n int, seen map[string]struct{}, id string) int {
	key := bulkUserKey(id)
	if key == "" {
		return n
	}
	if _, ok := seen[key]; ok {
		return n
	}
	seen[key] = struct{}{}
	ids[n] = strings.TrimSpace(id)
	return n + 1
}

func menteeIDsForBulk(groups []inputmodel.PairingBulkGroupInput, users map[string]*entity.User) []uint {
	total := 0
	for i := range groups {
		total += len(groups[i].Mentees)
	}
	seen := make(map[uint]struct{}, total)
	ids := make([]uint, total)
	n := 0
	for i := range groups {
		for j := range groups[i].Mentees {
			user := users[bulkUserKey(groups[i].Mentees[j].Uuid)]
			if user == nil || user.DeletedAt.Valid {
				continue
			}
			if _, ok := seen[user.ID]; ok {
				continue
			}
			seen[user.ID] = struct{}{}
			ids[n] = user.ID
			n++
		}
	}
	return ids[:n]
}

func bulkPairIssues(groups []inputmodel.PairingBulkGroupInput, users map[string]*entity.User, existing map[bulkPairKey]struct{}) []string {
	issues := make([]string, bulkPairCount(groups))
	seen := make(map[bulkPairKey]struct{}, len(issues))
	idx := 0
	for i := range groups {
		idx = fillBulkGroupIssues(issues, idx, &groups[i], users, existing, seen)
	}
	return issues
}

func fillBulkGroupIssues(issues []string, idx int, group *inputmodel.PairingBulkGroupInput, users map[string]*entity.User, existing, seen map[bulkPairKey]struct{}) int {
	mentor, mentorMsg := lookupBulkUser(users, group.Mentor)
	if len(group.Mentees) == 0 {
		issues[idx] = joinBulkIssue(mentorMsg, "メンティが指定されていません")
		return idx + 1
	}
	for i := range group.Mentees {
		issues[idx] = menteeBulkIssue(mentor, mentorMsg, group.Mentees[i], users, existing, seen)
		idx++
	}
	return idx
}

func menteeBulkIssue(mentor *entity.User, mentorMsg string, in inputmodel.PairingBulkPersonInput, users map[string]*entity.User, existing, seen map[bulkPairKey]struct{}) string {
	mentee, menteeMsg := lookupBulkUser(users, in)
	msg := joinBulkIssue(mentorMsg, menteeMsg)
	if mentor == nil || mentee == nil {
		return msg
	}
	if mentor.ID == mentee.ID {
		return joinBulkIssue(msg, "メンターと同じユーザをメンティに指定できません")
	}
	key := bulkPairKey{mentor: mentor.ID, mentee: mentee.ID}
	if _, ok := seen[key]; ok {
		return joinBulkIssue(msg, "ファイル内で同じペアが重複しています")
	}
	seen[key] = struct{}{}
	if _, ok := existing[key]; ok {
		return joinBulkIssue(msg, "登録済みのペアです")
	}
	return msg
}

func lookupBulkUser(users map[string]*entity.User, in inputmodel.PairingBulkPersonInput) (*entity.User, string) {
	user := users[bulkUserKey(in.Uuid)]
	if user == nil || user.DeletedAt.Valid {
		return nil, bulkResolvedPersonNotFoundMsg(in)
	}
	if user.Suspended {
		return nil, "停止中のユーザーです"
	}
	if msg := identityIssue(user, in); msg != "" {
		return nil, msg
	}
	return user, ""
}

func identityIssue(user *entity.User, in inputmodel.PairingBulkPersonInput) string {
	name := strings.TrimSpace(in.Name)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if name == "" && email == "" {
		return "氏名またはメールアドレスを指定してください"
	}
	if name != "" && strings.TrimSpace(user.Name) != name {
		return "氏名とメールアドレスが一致しません"
	}
	if email != "" && strings.ToLower(strings.TrimSpace(user.Email)) != email {
		return "氏名とメールアドレスが一致しません"
	}
	return ""
}

func newBulkPairings(groups []inputmodel.PairingBulkGroupInput, users map[string]*entity.User, createdByUserID uint) []entity.Pairing {
	n := 0
	for i := range groups {
		n += len(groups[i].Mentees)
	}
	pairs := make([]entity.Pairing, n)
	idx := 0
	for i := range groups {
		mentor := users[bulkUserKey(groups[i].Mentor.Uuid)]
		for j := range groups[i].Mentees {
			mentee := users[bulkUserKey(groups[i].Mentees[j].Uuid)]
			pairs[idx] = entity.Pairing{
				MentorID:        mentor.ID,
				MenteeID:        mentee.ID,
				CreatedByUserID: createdByUserID,
			}
			idx++
		}
	}
	return pairs
}

func bulkIssuesError(issues []string) error {
	n := 0
	for i := range issues {
		if issues[i] != "" {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	rows := make([]PairingBulkRowError, n)
	w := 0
	for i := range issues {
		if issues[i] == "" {
			continue
		}
		rows[w] = PairingBulkRowError{Index: i, Message: issues[i]}
		w++
	}
	return &PairingBulkError{Rows: rows}
}

func bulkPairCount(groups []inputmodel.PairingBulkGroupInput) int {
	n := 0
	for i := range groups {
		if len(groups[i].Mentees) == 0 {
			n++
			continue
		}
		n += len(groups[i].Mentees)
	}
	return n
}

func bulkUserKey(id string) string {
	return strings.ToLower(strings.TrimSpace(id))
}

func bulkResolvedPersonNotFoundMsg(in inputmodel.PairingBulkPersonInput) string {
	label := strings.TrimSpace(in.Email)
	if label == "" {
		label = strings.TrimSpace(in.Name)
	}
	return fmt.Sprintf("%s というユーザーは存在しません", label)
}

func joinBulkIssue(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + "。" + b
}
