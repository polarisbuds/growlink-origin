package lineworks_usecase

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"growlink/internal/domain/entity"
	"growlink/internal/domain/interface/repository/mock"
	"growlink/internal/domain/valueobject"
	"growlink/internal/shared/auth"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

type fakeSender struct {
	mu   sync.Mutex
	ids  []string
	text string
	fail map[string]error
}

func (f *fakeSender) SendUserMessage(_ context.Context, userID, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ids = append(f.ids, userID)
	f.text = text
	if err, ok := f.fail[userID]; ok {
		return err
	}
	return nil
}

func (f *fakeSender) joinedIDs() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return strings.Join(f.ids, ",")
}

func TestSendMessageMultiple(t *testing.T) {
	sender := &fakeSender{}
	uc := New(sender, nil, nil, nil)
	if err := uc.SendMessage(context.Background(), []string{" a ", "", "b"}, "  hello  "); err != nil {
		t.Fatal(err)
	}
	if sender.joinedIDs() != "a,b" || sender.text != "hello" {
		t.Fatalf("ids=%v text=%q", sender.ids, sender.text)
	}
}

func TestSendMessageContinuesAfterFailure(t *testing.T) {
	sender := &fakeSender{fail: map[string]error{"a": errors.New("down")}}
	uc := New(sender, nil, nil, nil)
	err := uc.SendMessage(context.Background(), []string{"a", "b"}, "hello")
	if err == nil || !strings.Contains(err.Error(), "a: down") {
		t.Fatal(err)
	}
	if sender.joinedIDs() != "a,b" {
		t.Fatalf("ids=%v", sender.ids)
	}
}

func TestSendMessageRejectsEmpty(t *testing.T) {
	uc := New(&fakeSender{}, nil, nil, nil)
	if err := uc.SendMessage(context.Background(), []string{"a"}, "  "); err == nil {
		t.Fatal("expected empty message")
	}
	if err := uc.SendMessage(context.Background(), []string{"", " "}, "hello"); err == nil {
		t.Fatal("expected empty ids")
	}
}

const (
	mentorLineWorksID = "mentor-lw"
	menteeLineWorksID = "mentee-lw"
)

func newNotifyFixture(mentorLW, menteeLW string) (*entity.Meeting, *entity.Pairing, *auth.CustomClaims) {
	mentorUUID := uuid.New()
	menteeUUID := uuid.New()
	meetingUUID := uuid.New()
	implementedAt := time.Date(2026, 3, 15, 10, 0, 0, 0, time.UTC)
	mentor := &entity.User{UUID: mentorUUID, Name: "メンター太郎", LineWorksID: mentorLW}
	mentee := &entity.User{UUID: menteeUUID, Name: "メンティー花子", LineWorksID: menteeLW}
	pairing := &entity.Pairing{Mentor: mentor, Mentee: mentee}
	pairing.ID = 7
	meeting := &entity.Meeting{
		UUID:          meetingUUID,
		PairingID:     pairing.ID,
		ImplementedAt: &implementedAt,
		Pairing:       pairing,
	}
	claims := &auth.CustomClaims{UUID: mentorUUID.String(), Name: "更新者", Email: "upd@example.com"}
	return meeting, pairing, claims
}

func expectSingleLoad(meetingRepo *mock.MockMeetingRepository, pairingRepo *mock.MockPairingRepository, msgRepo *mock.MockLineWorksMessageSettingRepository, meeting *entity.Meeting, pairing *entity.Pairing, kind valueobject.LineWorksMessageKind, content string, meetingLoads, pairingLoads int) {
	meetingRepo.EXPECT().GetByUUID(meeting.UUID).Return(meeting, nil).Times(meetingLoads)
	pairingRepo.EXPECT().Get(pairing.ID).Return(pairing, nil).Times(pairingLoads)
	msgRepo.EXPECT().GetLineWorksMessageByKind(gomock.Any(), kind).Return(&entity.LineWorksMessageSetting{Content: content}, nil)
}

func TestSendByKindWithLineWorksID(t *testing.T) {
	meeting, pairing, claims := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
	content := "本文"
	cases := []struct {
		name         string
		kind         valueobject.LineWorksMessageKind
		call         func(uc *LineWorksUsecase) error
		wantIDs      string
		meetingLoads int
		pairingLoads int
	}{
		{
			name: "提出はメンター",
			kind: valueobject.LineWorksMessageKindSubmit,
			call: func(uc *LineWorksUsecase) error {
				return uc.SendSubmitMsg(context.Background(), claims, meeting.UUID)
			},
			wantIDs:      mentorLineWorksID,
			meetingLoads: 1,
			pairingLoads: 1,
		},
		{
			name: "提出取消はメンター",
			kind: valueobject.LineWorksMessageKindCancelSubmitted,
			call: func(uc *LineWorksUsecase) error {
				return uc.SendCancelSubmittedMsg(context.Background(), claims, meeting.UUID)
			},
			wantIDs:      mentorLineWorksID,
			meetingLoads: 1,
			pairingLoads: 1,
		},
		{
			name: "未実施はメンター",
			kind: valueobject.LineWorksMessageKindNotConducted,
			call: func(uc *LineWorksUsecase) error {
				return uc.SendNotConductedMsg(context.Background(), claims, meeting.UUID)
			},
			wantIDs:      mentorLineWorksID,
			meetingLoads: 1,
			pairingLoads: 1,
		},
		{
			name: "未提出はメンティー",
			kind: valueobject.LineWorksMessageKindUnsubmitted,
			call: func(uc *LineWorksUsecase) error {
				return uc.SendUnsubmittedMsg(context.Background(), claims, meeting.UUID)
			},
			wantIDs:      menteeLineWorksID,
			meetingLoads: 1,
			pairingLoads: 1,
		},
		{
			name: "面談日設定は両方",
			kind: valueobject.LineWorksMessageKindSetImplementDate,
			call: func(uc *LineWorksUsecase) error {
				return uc.SendChangeImplementedAtMsg(context.Background(), claims, meeting.UUID)
			},
			wantIDs:      mentorLineWorksID + "," + menteeLineWorksID,
			meetingLoads: 1,
			pairingLoads: 1,
		},
		{
			name: "メンティー作成はメンターのみ",
			kind: valueobject.LineWorksMessageKindCreateMeeting,
			call: func(uc *LineWorksUsecase) error {
				menteeClaims := &auth.CustomClaims{UUID: pairing.Mentee.UUID.String(), Name: claims.Name, Email: claims.Email}
				return uc.SendCreateMeetingMsg(context.Background(), menteeClaims, meeting.UUID)
			},
			wantIDs:      mentorLineWorksID,
			meetingLoads: 2,
			pairingLoads: 1,
		},
		{
			name: "メンター作成はメンティーのみ",
			kind: valueobject.LineWorksMessageKindCreateMeeting,
			call: func(uc *LineWorksUsecase) error {
				return uc.SendCreateMeetingMsg(context.Background(), claims, meeting.UUID)
			},
			wantIDs:      menteeLineWorksID,
			meetingLoads: 2,
			pairingLoads: 1,
		},
		{
			name: "作成者が当事者以外は両方",
			kind: valueobject.LineWorksMessageKindCreateMeeting,
			call: func(uc *LineWorksUsecase) error {
				system := &auth.CustomClaims{UUID: uuid.NewString(), Name: "システム", Email: "system"}
				return uc.SendCreateMeetingMsg(context.Background(), system, meeting.UUID)
			},
			wantIDs:      mentorLineWorksID + "," + menteeLineWorksID,
			meetingLoads: 2,
			pairingLoads: 1,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			meetingRepo := mock.NewMockMeetingRepository(ctrl)
			pairingRepo := mock.NewMockPairingRepository(ctrl)
			msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
			expectSingleLoad(meetingRepo, pairingRepo, msgRepo, meeting, pairing, tt.kind, content, tt.meetingLoads, tt.pairingLoads)

			sender := &fakeSender{}
			uc := New(sender, msgRepo, meetingRepo, pairingRepo)
			if err := tt.call(uc); err != nil {
				t.Fatal(err)
			}
			if sender.joinedIDs() != tt.wantIDs || sender.text != content {
				t.Fatalf("ids=%s text=%q", sender.joinedIDs(), sender.text)
			}
		})
	}
}

func TestEmbedMessageTemplate(t *testing.T) {
	t.Setenv("BASE", "https://app.example")
	meeting, pairing, claims := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
	uc := New(nil, nil, nil, nil)

	cases := []struct {
		name   string
		msg    string
		direct bool
		want   string
	}{
		{name: "更新者名", msg: UPD_NAME, direct: true, want: "更新者"},
		{name: "更新者メール", msg: UPD_MAIL, direct: true, want: "upd@example.com"},
		{name: "メンティー名", msg: MENTEE_NAME, direct: true, want: "メンティー花子"},
		{name: "メンター名", msg: MENTOR_NAME, direct: true, want: "メンター太郎"},
		{name: "年", msg: IMP_YEAR, direct: true, want: "2026"},
		{name: "月", msg: IMP_MONTH, direct: true, want: "03"},
		{name: "日", msg: IMP_DAY, direct: true, want: "15"},
		{name: "面談URL", msg: URL, direct: true, want: "https://app.example/meeting/" + meeting.UUID.String() + " "},
		{name: "基底URL", msg: URL, direct: false, want: "https://app.example"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := uc.embededdingMessageTemplate(tt.msg, claims, meeting, pairing, tt.direct)
			if got != tt.want {
				t.Fatalf("got %q want %q", got, tt.want)
			}
		})
	}
}

func TestSendSubmitEmbedsTemplate(t *testing.T) {
	t.Setenv("BASE", "https://app.example")
	meeting, pairing, claims := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
	ctrl := gomock.NewController(t)
	meetingRepo := mock.NewMockMeetingRepository(ctrl)
	pairingRepo := mock.NewMockPairingRepository(ctrl)
	msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
	content := "[upd_name] [mentee] [year]/[month]/[day] [url]"
	expectSingleLoad(meetingRepo, pairingRepo, msgRepo, meeting, pairing, valueobject.LineWorksMessageKindSubmit, content, 1, 1)

	sender := &fakeSender{}
	uc := New(sender, msgRepo, meetingRepo, pairingRepo)
	if err := uc.SendSubmitMsg(context.Background(), claims, meeting.UUID); err != nil {
		t.Fatal(err)
	}
	want := "更新者 メンティー花子 2026/03/15 https://app.example/meeting/" + meeting.UUID.String() + " "
	if sender.text != want {
		t.Fatalf("text=%q", sender.text)
	}
}

func TestSkipWhenLineWorksIDMissing(t *testing.T) {
	meeting, pairing, claims := newNotifyFixture("", "")
	ctrl := gomock.NewController(t)
	meetingRepo := mock.NewMockMeetingRepository(ctrl)
	pairingRepo := mock.NewMockPairingRepository(ctrl)
	msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
	meetingRepo.EXPECT().GetByUUID(meeting.UUID).Return(meeting, nil).Times(2)
	pairingRepo.EXPECT().Get(pairing.ID).Return(pairing, nil).Times(2)

	sender := &fakeSender{}
	uc := New(sender, msgRepo, meetingRepo, pairingRepo)
	if err := uc.SendSubmitMsg(context.Background(), claims, meeting.UUID); err != nil {
		t.Fatal(err)
	}
	if err := uc.SendUnsubmittedMsg(context.Background(), claims, meeting.UUID); err != nil {
		t.Fatal(err)
	}
	if sender.joinedIDs() != "" {
		t.Fatalf("ids=%s", sender.joinedIDs())
	}
}

func TestSendBothUsesOnlyPresentLineWorksID(t *testing.T) {
	meeting, pairing, claims := newNotifyFixture(mentorLineWorksID, "")
	ctrl := gomock.NewController(t)
	meetingRepo := mock.NewMockMeetingRepository(ctrl)
	pairingRepo := mock.NewMockPairingRepository(ctrl)
	msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
	expectSingleLoad(meetingRepo, pairingRepo, msgRepo, meeting, pairing, valueobject.LineWorksMessageKindSetImplementDate, "日", 1, 1)

	sender := &fakeSender{}
	uc := New(sender, msgRepo, meetingRepo, pairingRepo)
	if err := uc.SendChangeImplementedAtMsg(context.Background(), claims, meeting.UUID); err != nil {
		t.Fatal(err)
	}
	if sender.joinedIDs() != mentorLineWorksID {
		t.Fatalf("ids=%s", sender.joinedIDs())
	}
}

func TestSendCreateMeetingMsgsRoutesWithoutPerItemFetch(t *testing.T) {
	menteeMade, pairing, _ := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
	ctrl := gomock.NewController(t)
	meetingRepo := mock.NewMockMeetingRepository(ctrl)
	pairingRepo := mock.NewMockPairingRepository(ctrl)
	msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
	meetingRepo.EXPECT().GetByUUIDs([]uuid.UUID{menteeMade.UUID}).Return([]entity.Meeting{*menteeMade}, nil)
	pairingRepo.EXPECT().GetByIDs([]uint{pairing.ID}).Return([]entity.Pairing{*pairing}, nil)
	msgRepo.EXPECT().GetLineWorksMessageByKind(gomock.Any(), valueobject.LineWorksMessageKindCreateMeeting).
		Return(&entity.LineWorksMessageSetting{Content: "作成"}, nil)

	sender := &fakeSender{}
	uc := New(sender, msgRepo, meetingRepo, pairingRepo)
	menteeClaims := &auth.CustomClaims{UUID: pairing.Mentee.UUID.String(), Name: "メンティー花子", Email: "m@example.com"}
	if err := uc.SendCreateMeetingMsgs(context.Background(), menteeClaims, []uuid.UUID{menteeMade.UUID}); err != nil {
		t.Fatal(err)
	}
	if sender.joinedIDs() != mentorLineWorksID || sender.text != "作成" {
		t.Fatalf("ids=%s text=%q", sender.joinedIDs(), sender.text)
	}
}

func TestSendErrors(t *testing.T) {
	meeting, pairing, claims := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
	ctx := context.Background()

	t.Run("面談取得失敗", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		meetingRepo := mock.NewMockMeetingRepository(ctrl)
		meetingRepo.EXPECT().GetByUUID(meeting.UUID).Return(nil, errors.New("db"))
		uc := New(&fakeSender{}, mock.NewMockLineWorksMessageSettingRepository(ctrl), meetingRepo, mock.NewMockPairingRepository(ctrl))
		if err := uc.SendSubmitMsg(ctx, claims, meeting.UUID); err == nil || !strings.Contains(err.Error(), "ミーティングの取得に失敗しました") {
			t.Fatal(err)
		}
	})

	t.Run("ペアリング取得失敗", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		meetingRepo := mock.NewMockMeetingRepository(ctrl)
		pairingRepo := mock.NewMockPairingRepository(ctrl)
		meetingRepo.EXPECT().GetByUUID(meeting.UUID).Return(meeting, nil)
		pairingRepo.EXPECT().Get(pairing.ID).Return(nil, errors.New("db"))
		uc := New(&fakeSender{}, mock.NewMockLineWorksMessageSettingRepository(ctrl), meetingRepo, pairingRepo)
		if err := uc.SendSubmitMsg(ctx, claims, meeting.UUID); err == nil || !strings.Contains(err.Error(), "ペアリングの取得に失敗しました") {
			t.Fatal(err)
		}
	})

	t.Run("文面取得失敗", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		meetingRepo := mock.NewMockMeetingRepository(ctrl)
		pairingRepo := mock.NewMockPairingRepository(ctrl)
		msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
		meetingRepo.EXPECT().GetByUUID(meeting.UUID).Return(meeting, nil)
		pairingRepo.EXPECT().Get(pairing.ID).Return(pairing, nil)
		msgRepo.EXPECT().GetLineWorksMessageByKind(gomock.Any(), valueobject.LineWorksMessageKindSubmit).Return(nil, errors.New("missing"))
		uc := New(&fakeSender{}, msgRepo, meetingRepo, pairingRepo)
		if err := uc.SendSubmitMsg(ctx, claims, meeting.UUID); err == nil || !strings.Contains(err.Error(), "missing") {
			t.Fatal(err)
		}
	})

	t.Run("送信失敗", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		meetingRepo := mock.NewMockMeetingRepository(ctrl)
		pairingRepo := mock.NewMockPairingRepository(ctrl)
		msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
		expectSingleLoad(meetingRepo, pairingRepo, msgRepo, meeting, pairing, valueobject.LineWorksMessageKindSubmit, "本文", 1, 1)
		sender := &fakeSender{fail: map[string]error{mentorLineWorksID: errors.New("down")}}
		uc := New(sender, msgRepo, meetingRepo, pairingRepo)
		if err := uc.SendSubmitMsg(ctx, claims, meeting.UUID); err == nil || !strings.Contains(err.Error(), "down") {
			t.Fatal(err)
		}
	})

	t.Run("複数件の面談取得失敗", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		meetingRepo := mock.NewMockMeetingRepository(ctrl)
		meetingRepo.EXPECT().GetByUUIDs([]uuid.UUID{meeting.UUID}).Return(nil, errors.New("db"))
		uc := New(&fakeSender{}, mock.NewMockLineWorksMessageSettingRepository(ctrl), meetingRepo, mock.NewMockPairingRepository(ctrl))
		if err := uc.SendCreateMeetingMsgs(ctx, claims, []uuid.UUID{meeting.UUID}); err == nil || !strings.Contains(err.Error(), "ミーティングの取得に失敗しました") {
			t.Fatal(err)
		}
	})
}
