package pairing_mng_usecase

import (
	"context"
	"fmt"
	"strings"

	inputmodel "growlink/internal/application/model/input_model"
	"growlink/internal/domain/entity"

	"golang.org/x/sync/errgroup"
)

func (uc PairingCreator) resolveBulkFileGroups(
	groups []bulkFileGroup,
	scope map[string]bool,
) (inputmodel.PairingBulkInput, []string, [][]uint, error) {
	emailKeys, nameKeys := uniqueBulkFileKeys(groups)
	var emailUsers, nameUsers []entity.User
	g, _ := errgroup.WithContext(context.Background())
	g.Go(func() error {
		found, err := uc.userRepo.GetByEmails(emailKeys)
		if err != nil {
			return fmt.Errorf("ユーザの情報取得に失敗しました: %w", err)
		}
		emailUsers = found
		return nil
	})
	g.Go(func() error {
		found, err := uc.userRepo.GetByNames(nameKeys)
		if err != nil {
			return fmt.Errorf("ユーザの情報取得に失敗しました: %w", err)
		}
		nameUsers = found
		return nil
	})
	if err := g.Wait(); err != nil {
		return inputmodel.PairingBulkInput{}, nil, nil, err
	}
	byEmail := usersByLowerEmail(emailUsers)
	byName := usersByTrimmedName(nameUsers)
	issues := make([]string, bulkFilePairCount(groups))
	outGroups := make([]inputmodel.PairingBulkGroupInput, len(groups))
	groupSharers := make([][]uint, len(groups))
	idx := 0
	for i := range groups {
		var sharerIDs []uint
		idx, outGroups[i], sharerIDs = fillResolvedBulkGroup(issues, idx, &groups[i], scope, byEmail, byName)
		groupSharers[i] = sharerIDs
	}
	return inputmodel.PairingBulkInput{Groups: outGroups}, issues, groupSharers, nil
}

func fillResolvedBulkGroup(
	issues []string,
	idx int,
	group *bulkFileGroup,
	scope map[string]bool,
	byEmail map[string][]entity.User,
	byName map[string][]entity.User,
) (int, inputmodel.PairingBulkGroupInput, []uint) {
	mentorUser, mentorMsg := resolveBulkFilePerson(group.Mentor, scope, byEmail, byName)
	mentorIn := bulkPersonFromFile(group.Mentor, mentorUser)
	out := inputmodel.PairingBulkGroupInput{
		Mentor:  mentorIn,
		Mentees: make([]inputmodel.PairingBulkPersonInput, len(group.Mentees)),
	}
	participantIDs := make(map[uint]struct{}, 1+len(group.Mentees))
	if mentorUser != nil {
		participantIDs[mentorUser.ID] = struct{}{}
	}
	if len(group.Mentees) == 0 {
		sharerMsg, sharerIDs := resolveBulkFileSharers(group.Sharers, participantIDs, byEmail, byName)
		issues[idx] = joinBulkIssue(joinBulkIssue(mentorMsg, "メンティが指定されていません"), sharerMsg)
		return idx + 1, out, sharerIDs
	}
	menteeMsgs := make([]string, len(group.Mentees))
	for i := range group.Mentees {
		menteeUser, menteeMsg := resolveBulkFilePerson(group.Mentees[i], scope, byEmail, byName)
		menteeMsgs[i] = menteeMsg
		if menteeUser != nil {
			participantIDs[menteeUser.ID] = struct{}{}
		}
		out.Mentees[i] = bulkPersonFromFile(group.Mentees[i], menteeUser)
	}
	sharerMsg, sharerIDs := resolveBulkFileSharers(group.Sharers, participantIDs, byEmail, byName)
	for i := range group.Mentees {
		issues[idx] = joinBulkIssue(joinBulkIssue(mentorMsg, menteeMsgs[i]), sharerMsg)
		idx++
	}
	return idx, out, sharerIDs
}

func resolveBulkFileSharers(
	sharers []bulkFilePerson,
	participantIDs map[uint]struct{},
	byEmail map[string][]entity.User,
	byName map[string][]entity.User,
) (string, []uint) {
	if len(sharers) == 0 {
		return "", nil
	}
	seen := make(map[uint]struct{}, len(sharers))
	ids := make([]uint, 0, len(sharers))
	var msgs []string
	for i := range sharers {
		user, msg := resolveBulkFileSharer(sharers[i], byEmail, byName)
		if msg != "" {
			msgs = append(msgs, msg)
			continue
		}
		if user == nil {
			continue
		}
		if _, ok := participantIDs[user.ID]; ok {
			msgs = append(msgs, "共有者にメンターまたはメンティは指定できません")
			continue
		}
		if _, ok := seen[user.ID]; ok {
			continue
		}
		seen[user.ID] = struct{}{}
		ids = append(ids, user.ID)
	}
	return joinBulkIssueMany(msgs), ids
}

func resolveBulkFileSharer(
	in bulkFilePerson,
	byEmail map[string][]entity.User,
	byName map[string][]entity.User,
) (*entity.User, string) {
	return resolveBulkFilePerson(in, nil, byEmail, byName)
}

func joinBulkIssueMany(msgs []string) string {
	if len(msgs) == 0 {
		return ""
	}
	out := msgs[0]
	for i := 1; i < len(msgs); i++ {
		out = joinBulkIssue(out, msgs[i])
	}
	return out
}

func resolveBulkFilePerson(
	in bulkFilePerson,
	scope map[string]bool,
	byEmail map[string][]entity.User,
	byName map[string][]entity.User,
) (*entity.User, string) {
	name := strings.TrimSpace(in.Name)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if name == "" && email == "" {
		return nil, "氏名またはメールアドレスを指定してください"
	}
	var user *entity.User
	var msg string
	if email != "" {
		user, msg = resolveBulkByEmail(name, email, byEmail)
	} else {
		user, msg = resolveBulkByName(name, byName)
	}
	if msg != "" || user == nil {
		if msg == "" {
			msg = bulkUserNotFoundMsg(in)
		}
		return nil, msg
	}
	if !bulkUserInScope(user, scope) {
		return nil, bulkUserNotFoundMsg(in)
	}
	return user, ""
}

func resolveBulkByEmail(name, email string, byEmail map[string][]entity.User) (*entity.User, string) {
	candidates := byEmail[email]
	if len(candidates) == 0 {
		return nil, ""
	}
	if len(candidates) > 1 {
		return nil, "メールアドレスが重複しています"
	}
	user := &candidates[0]
	if name != "" && strings.TrimSpace(user.Name) != name {
		return nil, "氏名とメールアドレスが一致しません"
	}
	return user, ""
}

func resolveBulkByName(name string, byName map[string][]entity.User) (*entity.User, string) {
	candidates := byName[name]
	if len(candidates) == 0 {
		return nil, ""
	}
	if len(candidates) > 1 {
		return nil, "同姓同名のためメールアドレスを指定してください"
	}
	return &candidates[0], ""
}

func bulkUserNotFoundMsg(in bulkFilePerson) string {
	return fmt.Sprintf("%s というユーザーは存在しません", bulkFilePersonLabel(in))
}

func bulkFilePersonLabel(in bulkFilePerson) string {
	if strings.TrimSpace(in.Email) != "" {
		return strings.TrimSpace(in.Email)
	}
	return strings.TrimSpace(in.Name)
}

func bulkPersonFromFile(in bulkFilePerson, user *entity.User) inputmodel.PairingBulkPersonInput {
	out := inputmodel.PairingBulkPersonInput{
		Name:  strings.TrimSpace(in.Name),
		Email: strings.TrimSpace(in.Email),
	}
	if user != nil {
		out.Uuid = user.UUID.String()
	}
	return out
}

func bulkUserInScope(user *entity.User, scope map[string]bool) bool {
	if scope == nil {
		return true
	}
	return scope[user.UUID.String()]
}

func uniqueBulkFileKeys(groups []bulkFileGroup) (emails, names []string) {
	emailSeen := make(map[string]struct{})
	nameSeen := make(map[string]struct{})
	for i := range groups {
		collectBulkFilePersonKeys(&groups[i].Mentor, emailSeen, nameSeen)
		for j := range groups[i].Mentees {
			collectBulkFilePersonKeys(&groups[i].Mentees[j], emailSeen, nameSeen)
		}
		for j := range groups[i].Sharers {
			collectBulkFilePersonKeys(&groups[i].Sharers[j], emailSeen, nameSeen)
		}
	}
	emails = make([]string, 0, len(emailSeen))
	for key := range emailSeen {
		emails = append(emails, key)
	}
	names = make([]string, 0, len(nameSeen))
	for key := range nameSeen {
		names = append(names, key)
	}
	return emails, names
}

func collectBulkFilePersonKeys(in *bulkFilePerson, emailSeen, nameSeen map[string]struct{}) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email != "" {
		emailSeen[email] = struct{}{}
		return
	}
	name := strings.TrimSpace(in.Name)
	if name != "" {
		nameSeen[name] = struct{}{}
	}
}

func usersByLowerEmail(users []entity.User) map[string][]entity.User {
	out := make(map[string][]entity.User, len(users))
	for i := range users {
		key := strings.ToLower(strings.TrimSpace(users[i].Email))
		out[key] = append(out[key], users[i])
	}
	return out
}

func usersByTrimmedName(users []entity.User) map[string][]entity.User {
	out := make(map[string][]entity.User, len(users))
	for i := range users {
		key := strings.TrimSpace(users[i].Name)
		out[key] = append(out[key], users[i])
	}
	return out
}

func bulkFilePairCount(groups []bulkFileGroup) int {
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

func expandGroupSharersToPairs(groups []inputmodel.PairingBulkGroupInput, groupSharers [][]uint) [][]uint {
	n := bulkPairCount(groups)
	out := make([][]uint, n)
	idx := 0
	for i := range groups {
		if len(groups[i].Mentees) == 0 {
			out[idx] = groupSharers[i]
			idx++
			continue
		}
		for range groups[i].Mentees {
			out[idx] = groupSharers[i]
			idx++
		}
	}
	return out
}
