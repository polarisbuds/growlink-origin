package pairing_mng_usecase_test

import (
	"errors"
	"strings"
	"testing"

	inputmodel "growlink/internal/application/model/input_model"
	pairing_mng_usecase "growlink/internal/application/usecase/management_usecase/pairing_management_usecase"
	"growlink/internal/domain/entity"
	repomock "growlink/internal/domain/interface/repository/mock"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"gorm.io/gorm"
)

const (
	bulkMentorUUID = "11111111-1111-1111-1111-111111111111"
	bulkMenteeUUID = "22222222-2222-2222-2222-222222222222"
	bulkOtherUUID  = "33333333-3333-3333-3333-333333333333"
	bulkCreatedBy  = uint(9)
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

func bulkPerson(id, name, email string) inputmodel.PairingBulkPersonInput {
	return inputmodel.PairingBulkPersonInput{Uuid: id, Name: name, Email: email}
}

func oneBulkGroup(mentor, mentee inputmodel.PairingBulkPersonInput) inputmodel.PairingBulkInput {
	return inputmodel.PairingBulkInput{Groups: []inputmodel.PairingBulkGroupInput{{
		Mentor:  mentor,
		Mentees: []inputmodel.PairingBulkPersonInput{mentee},
	}}}
}

func expectBulkLookups(user *repomock.MockUserRepository, pairing *repomock.MockPairingRepository, users []entity.User, menteeIDs []uint, existing []entity.Pairing) {
	user.EXPECT().GetByUUIDs(gomock.Any()).Return(users, nil)
	pairing.EXPECT().GetByMenteeIDs(menteeIDs).Return(existing, nil)
}

func expectOnePair(t *testing.T, pairing *repomock.MockPairingRepository, mentorID, menteeID uint) {
	t.Helper()
	pairing.EXPECT().CreatePairings(gomock.Any()).DoAndReturn(func(pairs []entity.Pairing) error {
		if len(pairs) != 1 || pairs[0].MentorID != mentorID || pairs[0].MenteeID != menteeID || pairs[0].CreatedByUserID != bulkCreatedBy {
			t.Fatalf("pairs = %+v", pairs)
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

func TestCreatePairingsFromBulk_ByName(t *testing.T) {
	uc, pairing, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	mentee := newBulkUser(2, bulkMenteeUUID, "佐藤花子", "hana@example.com")
	expectBulkLookups(user, pairing, []entity.User{mentor, mentee}, []uint{2}, nil)
	expectOnePair(t, pairing, 1, 2)

	err := uc.CreatePairingsFromBulk(oneBulkGroup(
		bulkPerson(bulkMentorUUID, "山田太郎", ""),
		bulkPerson(bulkMenteeUUID, "佐藤花子", ""),
	), bulkCreatedBy)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreatePairingsFromBulk_ByEmail(t *testing.T) {
	uc, pairing, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	mentee := newBulkUser(2, bulkMenteeUUID, "佐藤花子", "hana@example.com")
	expectBulkLookups(user, pairing, []entity.User{mentor, mentee}, []uint{2}, nil)
	expectOnePair(t, pairing, 1, 2)

	err := uc.CreatePairingsFromBulk(oneBulkGroup(
		bulkPerson(bulkMentorUUID, "", "Taro@Example.com"),
		bulkPerson(bulkMenteeUUID, "", "hana@example.com"),
	), bulkCreatedBy)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreatePairingsFromBulk_SameNameByEmail(t *testing.T) {
	uc, pairing, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	sameA := newBulkUser(2, bulkMenteeUUID, "佐藤花子", "a@example.com")
	sameB := newBulkUser(3, bulkOtherUUID, "佐藤花子", "b@example.com")
	expectBulkLookups(user, pairing, []entity.User{mentor, sameA, sameB}, []uint{3}, nil)
	expectOnePair(t, pairing, 1, 3)

	err := uc.CreatePairingsFromBulk(oneBulkGroup(
		bulkPerson(bulkMentorUUID, "山田太郎", ""),
		bulkPerson(bulkOtherUUID, "佐藤花子", "b@example.com"),
	), bulkCreatedBy)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreatePairingsFromBulk_NameEmailMismatch(t *testing.T) {
	uc, pairing, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	mentee := newBulkUser(2, bulkMenteeUUID, "佐藤花子", "hana@example.com")
	expectBulkLookups(user, pairing, []entity.User{mentor, mentee}, []uint{2}, nil)

	err := uc.CreatePairingsFromBulk(oneBulkGroup(
		bulkPerson(bulkMentorUUID, "山田太郎", ""),
		bulkPerson(bulkMenteeUUID, "別の人", "hana@example.com"),
	), bulkCreatedBy)
	assertBulkIssue(t, err, 0, "一致しません")
}

func TestCreatePairingsFromBulk_ExistingPair(t *testing.T) {
	uc, pairing, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	mentee := newBulkUser(2, bulkMenteeUUID, "佐藤花子", "hana@example.com")
	expectBulkLookups(user, pairing, []entity.User{mentor, mentee}, []uint{2}, []entity.Pairing{{
		MentorID: 1,
		MenteeID: 2,
	}})

	err := uc.CreatePairingsFromBulk(oneBulkGroup(
		bulkPerson(bulkMentorUUID, "山田太郎", ""),
		bulkPerson(bulkMenteeUUID, "佐藤花子", ""),
	), bulkCreatedBy)
	assertBulkIssue(t, err, 0, "登録済み")
}

func TestCreatePairingsFromBulk_DuplicateInFile(t *testing.T) {
	uc, pairing, user := newPairingCreator(t)
	mentor := newBulkUser(1, bulkMentorUUID, "山田太郎", "taro@example.com")
	mentee := newBulkUser(2, bulkMenteeUUID, "佐藤花子", "hana@example.com")
	expectBulkLookups(user, pairing, []entity.User{mentor, mentee}, []uint{2}, nil)

	err := uc.CreatePairingsFromBulk(inputmodel.PairingBulkInput{Groups: []inputmodel.PairingBulkGroupInput{{
		Mentor: bulkPerson(bulkMentorUUID, "山田太郎", ""),
		Mentees: []inputmodel.PairingBulkPersonInput{
			bulkPerson(bulkMenteeUUID, "佐藤花子", ""),
			bulkPerson(bulkMenteeUUID, "佐藤花子", ""),
		},
	}}}, bulkCreatedBy)
	assertBulkIssue(t, err, 1, "重複")
}
