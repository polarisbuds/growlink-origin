package pairing_mng_usecase_test

import (
	"errors"
	"strings"
	"testing"

	pairing_mng_usecase "growlink/internal/application/usecase/management_usecase/pairing_management_usecase"
	"growlink/internal/domain/entity"
	repomock "growlink/internal/domain/interface/repository/mock"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"gorm.io/gorm"
)

const (
	bulkMentorUUID  = "11111111-1111-1111-1111-111111111111"
	bulkMenteeUUID  = "22222222-2222-2222-2222-222222222222"
	bulkOtherUUID   = "33333333-3333-3333-3333-333333333333"
	bulkSharerUUID  = "44444444-4444-4444-4444-444444444444"
	bulkCreatedBy   = uint(9)
)

func newPairingCreator(t *testing.T) (*pairing_mng_usecase.PairingCreator, *repomock.MockPairingRepository, *repomock.MockUserRepository) {
	t.Helper()
	ctrl := gomock.NewController(t)
	pairing := repomock.NewMockPairingRepository(ctrl)
	user := repomock.NewMockUserRepository(ctrl)
	return pairing_mng_usecase.NewPairingCreator(pairing, user), pairing, user
}

func newBulkUser(id uint, raw, name, email string) entity.User {
	return entity.User{
		Model: gorm.Model{ID: id},
		UUID:  uuid.MustParse(raw),
		Name:  name,
		Email: email,
	}
}

func bulkJSONPair(mentorName, menteeName string) []byte {
	return []byte(`[{"mentor":"` + mentorName + `","mentees":["` + menteeName + `"]}]`)
}

func bulkJSONPairEmail(mentorEmail, menteeEmail string) []byte {
	return []byte(`[{"mentor":"` + mentorEmail + `","mentees":["` + menteeEmail + `"]}]`)
}

func expectBulkFileLookups(
	user *repomock.MockUserRepository,
	names, emails []entity.User,
	resolved []entity.User,
) {
	user.EXPECT().GetByEmails(gomock.Any()).Return(emails, nil)
	user.EXPECT().GetByNames(gomock.Any()).Return(names, nil)
	user.EXPECT().GetByUUIDs(gomock.Any()).Return(resolved, nil)
}

func expectOnePair(t *testing.T, pairing *repomock.MockPairingRepository, mentorID, menteeID uint, sharerIDs []uint) {
	t.Helper()
	pairing.EXPECT().CreatePairingsWithSharers(gomock.Any(), gomock.Any()).DoAndReturn(func(pairs []entity.Pairing, sharers [][]uint) error {
		if len(pairs) != 1 || pairs[0].MentorID != mentorID || pairs[0].MenteeID != menteeID || pairs[0].CreatedByUserID != bulkCreatedBy {
			t.Fatalf("pairs = %+v", pairs)
		}
		if len(sharers) != 1 {
			t.Fatalf("sharers = %+v", sharers)
		}
		if len(sharerIDs) == 0 {
			if len(sharers[0]) != 0 {
				t.Fatalf("sharers[0] = %+v", sharers[0])
			}
			return nil
		}
		if len(sharers[0]) != len(sharerIDs) || sharers[0][0] != sharerIDs[0] {
			t.Fatalf("sharers = %+v want %v", sharers, sharerIDs)
		}
		return nil
	})
}

func assertBulkIssue(t *testing.T, err error, index int, contains string) {
	t.Helper()
	var bulk *pairing_mng_usecase.PairingBulkError
	if !errors.As(err, &bulk) {
		t.Fatalf("err = %v", err)
	}
	for i := range bulk.Rows {
		if bulk.Rows[i].Index == index && strings.Contains(bulk.Rows[i].Message, contains) {
			return
		}
	}
	t.Fatalf("rows = %+v", bulk.Rows)
}

func TestCreatePairingsFromFile_ByName(t *testing.T) {
	uc, pairing, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	mentee := newBulkUser(2, bulkMenteeUUID, "佐藤花子", "hana@example.com")
	expectBulkFileLookups(user, []entity.User{mentor, mentee}, nil, []entity.User{mentor, mentee})
	pairing.EXPECT().GetByMenteeIDs([]uint{2}).Return(nil, nil)
	expectOnePair(t, pairing, 1, 2, nil)

	err := uc.CreatePairingsFromFile(bulkJSONPair("山田太郎", "佐藤花子"), "json", nil, bulkCreatedBy)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreatePairingsFromFile_ByEmail(t *testing.T) {
	uc, pairing, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	mentee := newBulkUser(2, bulkMenteeUUID, "佐藤花子", "hana@example.com")
	expectBulkFileLookups(user, nil, []entity.User{mentor, mentee}, []entity.User{mentor, mentee})
	pairing.EXPECT().GetByMenteeIDs([]uint{2}).Return(nil, nil)
	expectOnePair(t, pairing, 1, 2, nil)

	err := uc.CreatePairingsFromFile(bulkJSONPairEmail("Taro@Example.com", "hana@example.com"), "json", nil, bulkCreatedBy)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreatePairingsFromFile_SameNameByEmail(t *testing.T) {
	uc, pairing, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	sameA := newBulkUser(2, bulkMenteeUUID, "佐藤花子", "a@example.com")
	sameB := newBulkUser(3, bulkOtherUUID, "佐藤花子", "b@example.com")
	data := []byte(`[{"mentor":"山田太郎","mentees":["b@example.com"]}]`)
	expectBulkFileLookups(user, []entity.User{mentor, sameA, sameB}, []entity.User{sameB}, []entity.User{mentor, sameB})
	pairing.EXPECT().GetByMenteeIDs([]uint{3}).Return(nil, nil)
	expectOnePair(t, pairing, 1, 3, nil)

	err := uc.CreatePairingsFromFile(data, "json", nil, bulkCreatedBy)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreatePairingsFromFile_UserNotFound(t *testing.T) {
	uc, _, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	expectBulkFileLookups(user, []entity.User{mentor}, nil, []entity.User{mentor})

	err := uc.CreatePairingsFromFile(bulkJSONPair("山田太郎", "佐藤花子"), "json", nil, bulkCreatedBy)
	assertBulkIssue(t, err, 0, "佐藤花子 というユーザーは存在しません")
}

func TestCreatePairingsFromFile_ExistingPair(t *testing.T) {
	uc, pairing, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	mentee := newBulkUser(2, bulkMenteeUUID, "佐藤花子", "hana@example.com")
	expectBulkFileLookups(user, []entity.User{mentor, mentee}, nil, []entity.User{mentor, mentee})
	pairing.EXPECT().GetByMenteeIDs([]uint{2}).Return([]entity.Pairing{{
		MentorID: 1,
		MenteeID: 2,
	}}, nil)

	err := uc.CreatePairingsFromFile(bulkJSONPair("山田太郎", "佐藤花子"), "json", nil, bulkCreatedBy)
	assertBulkIssue(t, err, 0, "登録済み")
}

func TestCreatePairingsFromFile_DuplicateInFile(t *testing.T) {
	uc, pairing, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	mentee := newBulkUser(2, bulkMenteeUUID, "佐藤花子", "hana@example.com")
	data := []byte(`[{"mentor":"山田太郎","mentees":["佐藤花子","佐藤花子"]}]`)
	expectBulkFileLookups(user, []entity.User{mentor, mentee}, nil, []entity.User{mentor, mentee})
	pairing.EXPECT().GetByMenteeIDs([]uint{2}).Return(nil, nil)

	err := uc.CreatePairingsFromFile(data, "json", nil, bulkCreatedBy)
	assertBulkIssue(t, err, 1, "重複")
}

func TestCreatePairingsFromFile_WithSharers(t *testing.T) {
	uc, pairing, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	mentee := newBulkUser(2, bulkMenteeUUID, "佐藤花子", "hana@example.com")
	sharer := newBulkUser(4, bulkSharerUUID, "鈴木一郎", "ichiro@example.com")
	data := []byte(`[{"mentor":"山田太郎","mentees":["佐藤花子"],"sharers":["鈴木一郎"]}]`)
	expectBulkFileLookups(user, []entity.User{mentor, mentee, sharer}, nil, []entity.User{mentor, mentee})
	pairing.EXPECT().GetByMenteeIDs([]uint{2}).Return(nil, nil)
	expectOnePair(t, pairing, 1, 2, []uint{4})

	err := uc.CreatePairingsFromFile(data, "json", nil, bulkCreatedBy)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreatePairingsFromFile_SharerNotFound(t *testing.T) {
	uc, pairing, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	mentee := newBulkUser(2, bulkMenteeUUID, "佐藤花子", "hana@example.com")
	data := []byte(`[{"mentor":"山田太郎","mentees":["佐藤花子"],"sharers":["存在しない人"]}]`)
	expectBulkFileLookups(user, []entity.User{mentor, mentee}, nil, []entity.User{mentor, mentee})
	pairing.EXPECT().GetByMenteeIDs([]uint{2}).Return(nil, nil)

	err := uc.CreatePairingsFromFile(data, "json", nil, bulkCreatedBy)
	assertBulkIssue(t, err, 0, "存在しない人 というユーザーは存在しません")
}

func TestCreatePairingsFromFile_SharerIsMentor(t *testing.T) {
	uc, pairing, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	mentee := newBulkUser(2, bulkMenteeUUID, "佐藤花子", "hana@example.com")
	data := []byte(`[{"mentor":"山田太郎","mentees":["佐藤花子"],"sharers":["山田太郎"]}]`)
	expectBulkFileLookups(user, []entity.User{mentor, mentee}, nil, []entity.User{mentor, mentee})
	pairing.EXPECT().GetByMenteeIDs([]uint{2}).Return(nil, nil)

	err := uc.CreatePairingsFromFile(data, "json", nil, bulkCreatedBy)
	assertBulkIssue(t, err, 0, "共有者にメンターまたはメンティは指定できません")
}