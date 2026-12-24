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

type sentPayload struct {
	userID string
	text   string
}

type fakeSender struct {
	mu       sync.Mutex
	messages []sentPayload
	fail     map[string]error
}

func (f *fakeSender) SendUserMessage(_ context.Context, userID, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.messages = append(f.messages, sentPayload{userID: userID, text: text})
	if err, ok := f.fail[userID]; ok {
		return err
	}
	return nil
}

func (f *fakeSender) joinedIDs() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	ids := make([]string, len(f.messages))
	for idx := range f.messages {
		ids[idx] = f.messages[idx].userID
	}
	return strings.Join(ids, ",")
}

func (f *fakeSender) lastText() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.messages) == 0 {
		return ""
	}
	return f.messages[len(f.messages)-1].text
}

func assertJoinedIDsUnordered(t *testing.T, got, want string) {
	t.Helper()
	gotParts := strings.Split(got, ",")
	wantParts := strings.Split(want, ",")
	if len(gotParts) != len(wantParts) {
		t.Fatalf("ids=%s want=%s", got, want)
	}
	wantSet := make(map[string]struct{}, len(wantParts))
	for idx := range wantParts {
		wantSet[wantParts[idx]] = struct{}{}
	}
	for idx := range gotParts {
		if _, ok := wantSet[gotParts[idx]]; !ok {
			t.Fatalf("ids=%s want=%s", got, want)
		}
	}
}

func (f *fakeSender) textByUserID(userID string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	for idx := range f.messages {
		if f.messages[idx].userID == userID {
			return f.messages[idx].text
		}
	}
	return ""
}

const (
	mentorLineWorksID = "mentor-lw"
	menteeLineWorksID = "mentee-lw"
)

const roleBlockTemplate = "{#mentor}メンター向け{/mentor}\n{#mentee}メンティー向け{/mentee}"

func newNotifyFixture(mentorLW, menteeLW string) (*entity.Meeting, *entity.Pairing, *auth.CustomClaims) {
	mentorUUID := uuid.New()
	menteeUUID := uuid.New()
	meetingUUID := uuid.New()
	implementedAt := time.Date(2026, 3, 15, 10, 0, 0, 0, time.UTC)
	mentor := &entity.User{UUID: mentorUUID, Name: "メンター太郎", LineWorksID: mentorLW}
	mentor.ID = 1
	enableLineWorksNotify(mentor)
	mentee := &entity.User{UUID: menteeUUID, Name: "メンティー花子", LineWorksID: menteeLW}
	mentee.ID = 2
	enableLineWorksNotify(mentee)
	pairing := &entity.Pairing{Mentor: mentor, Mentee: mentee, MentorID: mentor.ID, MenteeID: mentee.ID}
	pairing.ID = 7
	meeting := &entity.Meeting{
		UUID:        meetingUUID,
		PairingID:   pairing.ID,
		ScheduledAt: implementedAt,
		Pairing:     pairing,
	}
	claims := &auth.CustomClaims{
		UserID: mentor.ID,
		UUID:   mentorUUID.String(),
		Name:   "更新者",
		Email:  "upd@example.com",
	}
	return meeting, pairing, claims
}

func enableLineWorksNotify(user *entity.User) {
	user.NotifyRemindEnabled = true
	user.NotifySubmitEnabled = true
	user.NotifyCancelSubmittedEnabled = true
	user.NotifyCreateMeetingEnabled = true
	user.NotifySetImplementDateEnabled = true
	user.NotifyClearImplementDateEnabled = true
}

func expectSingleLoad(meetingRepo *mock.MockMeetingRepository, pairingRepo *mock.MockPairingRepository, msgRepo *mock.MockLineWorksMessageSettingRepository, meeting *entity.Meeting, pairing *entity.Pairing, kind valueobject.LineWorksMessageKind, content string, meetingLoads, pairingLoads int) {
	meetingRepo.EXPECT().GetByUUID(meeting.UUID).Return(meeting, nil).Times(meetingLoads)
	pairingRepo.EXPECT().Get(pairing.ID).Return(pairing, nil).Times(pairingLoads)
	msgRepo.EXPECT().GetLineWorksMessageByKind(gomock.Any(), kind).Return(&entity.LineWorksMessageSetting{Content: content}, nil)
}

func TestCutOfControlSyntax(t *testing.T) {
	const multiLineTemplate = "お知らせ\n{#mentor}\n本文\n{/mentor}\n共通\n{#mentee}メンティー用{/mentee}"
	const trailingTextTemplate = "{#mentor}\n本文\n{/mentor}共通\n{#mentee}メンティー用{/mentee}"
	const trailingTextTemplateByOneline = "タイトル{#mentor}メンター用{/mentor}\nタイトル行の一つ下の文字列"

	tests := []struct {
		name   string
		msg    string
		sender valueobject.LineWorksMessageSenderKind
		want   string
	}{
		{
			name:   "1行ブロック_送信者メンティー(メンター向けを残す)",
			msg:    roleBlockTemplate,
			sender: valueobject.SenderIsMentee,
			want:   "メンター向け\n",
		},
		{
			name:   "1行ブロック_送信者メンター(メンティー向けを残す)",
			msg:    roleBlockTemplate,
			sender: valueobject.SenderIsMentor,
			want:   "メンティー向け",
		},
		{
			name:   "複数行ブロック_送信者メンティー(開始行・終了行の改行を残さない)",
			msg:    multiLineTemplate,
			sender: valueobject.SenderIsMentee,
			want:   "お知らせ\n本文\n共通\n",
		},
		{
			name:   "複数行ブロック_送信者メンター(開始〜終了行を行ごと削除)",
			msg:    multiLineTemplate,
			sender: valueobject.SenderIsMentor,
			want:   "お知らせ\n共通\nメンティー用",
		},
		{
			name:   "終了タグ後ろの共通文字は残す",
			msg:    trailingTextTemplate,
			sender: valueobject.SenderIsMentor,
			want:   "共通\nメンティー用",
		},
		{
			name:   "1行ブロック_開始制御タグ前に文字が存在する(開始制御タグ前に改行を挿入)",
			msg:    trailingTextTemplateByOneline,
			sender: valueobject.SenderIsMentor,
			want:   "タイトル\nタイトル行の一つ下の文字列",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cutOfControlSyntax(tt.msg, tt.sender)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("削除対象ブロックなしは残す側のタグのみ除去", func(t *testing.T) {
		got, err := cutOfControlSyntax("{#mentee}メンティーのみ{/mentee}", valueobject.SenderIsMentor)
		if err != nil {
			t.Fatal(err)
		}
		if got != "メンティーのみ" {
			t.Fatalf("got %q", got)
		}
	})

	t.Run("タグなしはそのまま返す", func(t *testing.T) {
		got, err := cutOfControlSyntax("plain text", valueobject.SenderIsMentor)
		if err != nil {
			t.Fatal(err)
		}
		if got != "plain text" {
			t.Fatalf("got %q", got)
		}
	})

	t.Run("システム送信者はエラー", func(t *testing.T) {
		_, err := cutOfControlSyntax(roleBlockTemplate, valueobject.SenderIsSystem)
		if err == nil {
			t.Fatal("expected error for system sender")
		}
	})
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
			name: "面談日設定はメンター操作でメンティーのみ",
			kind: valueobject.LineWorksMessageKindSetImplementDate,
			call: func(uc *LineWorksUsecase) error {
				return uc.SendChangeScheduledAtMsg(context.Background(), claims, meeting.UUID)
			},
			wantIDs:      menteeLineWorksID,
			meetingLoads: 1,
			pairingLoads: 1,
		},
		{
			name: "メンティー作成はメンターのみ",
			kind: valueobject.LineWorksMessageKindCreateMeetingByManual,
			call: func(uc *LineWorksUsecase) error {
				menteeClaims := &auth.CustomClaims{
					UserID: pairing.MenteeID,
					UUID:   pairing.Mentee.UUID.String(),
					Name:   claims.Name,
					Email:  claims.Email,
				}
				return uc.SendCreateMeetingMsg(context.Background(), menteeClaims, meeting.UUID)
			},
			wantIDs:      mentorLineWorksID,
			meetingLoads: 2,
			pairingLoads: 1,
		},
		{
			name: "メンター作成はメンティーのみ",
			kind: valueobject.LineWorksMessageKindCreateMeetingByManual,
			call: func(uc *LineWorksUsecase) error {
				return uc.SendCreateMeetingMsg(context.Background(), claims, meeting.UUID)
			},
			wantIDs:      menteeLineWorksID,
			meetingLoads: 2,
			pairingLoads: 1,
		},
		{
			name: "作成者が当事者以外は両方",
			kind: valueobject.LineWorksMessageKindCreateMeetingByManual,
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
			if strings.Contains(tt.wantIDs, ",") {
				assertJoinedIDsUnordered(t, sender.joinedIDs(), tt.wantIDs)
			} else if sender.joinedIDs() != tt.wantIDs {
				t.Fatalf("ids=%s", sender.joinedIDs())
			}
			if sender.lastText() != content {
				t.Fatalf("text=%q", sender.lastText())
			}
		})
	}
}

func TestSendCreateMeetingSystemSplitsRoleBlocksPerRecipient(t *testing.T) {
	meeting, pairing, _ := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
	ctrl := gomock.NewController(t)
	meetingRepo := mock.NewMockMeetingRepository(ctrl)
	pairingRepo := mock.NewMockPairingRepository(ctrl)
	msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
	expectSingleLoad(meetingRepo, pairingRepo, msgRepo, meeting, pairing, valueobject.LineWorksMessageKindCreateMeetingByManual, roleBlockTemplate, 2, 1)

	sender := &fakeSender{}
	uc := New(sender, msgRepo, meetingRepo, pairingRepo)
	system := &auth.CustomClaims{UUID: uuid.NewString(), Name: "システム", Email: "system"}
	if err := uc.SendCreateMeetingMsg(context.Background(), system, meeting.UUID); err != nil {
		t.Fatal(err)
	}
	assertJoinedIDsUnordered(t, sender.joinedIDs(), mentorLineWorksID+","+menteeLineWorksID)
	if got := strings.TrimSpace(sender.textByUserID(mentorLineWorksID)); got != "メンター向け" {
		t.Fatalf("mentor text=%q", got)
	}
	if got := strings.TrimSpace(sender.textByUserID(menteeLineWorksID)); got != "メンティー向け" {
		t.Fatalf("mentee text=%q", got)
	}
}

func TestSendCreateMeetingMenteeCreatorCutsMenteeBlock(t *testing.T) {
	meeting, pairing, _ := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
	ctrl := gomock.NewController(t)
	meetingRepo := mock.NewMockMeetingRepository(ctrl)
	pairingRepo := mock.NewMockPairingRepository(ctrl)
	msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
	meetingRepo.EXPECT().GetByUUIDs([]uuid.UUID{meeting.UUID}).Return([]entity.Meeting{*meeting}, nil)
	pairingRepo.EXPECT().GetByIDs([]uint{pairing.ID}).Return([]entity.Pairing{*pairing}, nil)
	msgRepo.EXPECT().GetLineWorksMessageByKind(gomock.Any(), valueobject.LineWorksMessageKindCreateMeetingByManual).
		Return(&entity.LineWorksMessageSetting{Content: roleBlockTemplate}, nil)

	sender := &fakeSender{}
	uc := New(sender, msgRepo, meetingRepo, pairingRepo)
	menteeClaims := &auth.CustomClaims{
		UserID: pairing.MenteeID,
		UUID:   pairing.Mentee.UUID.String(),
		Name:   "メンティー花子",
		Email:  "m@example.com",
	}
	if err := uc.SendCreateMeetingMsgs(context.Background(), menteeClaims, []uuid.UUID{meeting.UUID}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(sender.textByUserID(mentorLineWorksID)); got != "メンター向け" {
		t.Fatalf("text=%q", got)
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
		{name: "面談URL", msg: URL, direct: true, want: "https://app.example/meetings/" + meeting.UUID.String() + " "},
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

func TestEmbedMessageTemplateUsesBasePathInProduct(t *testing.T) {
	t.Setenv("BASE", "https://app.example")
	t.Setenv("MODE", "PRODUCT")
	t.Setenv("BASE_PATH", "/growlink")
	meeting, pairing, claims := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
	uc := New(nil, nil, nil, nil)

	got := uc.embededdingMessageTemplate(URL, claims, meeting, pairing, true)
	want := "https://app.example/growlink/meetings/" + meeting.UUID.String() + " "
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	got = uc.embededdingMessageTemplate(URL, claims, meeting, pairing, false)
	if got != "https://app.example/growlink" {
		t.Fatalf("got %q", got)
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
	want := "更新者 メンティー花子 2026/03/15 https://app.example/meetings/" + meeting.UUID.String() + " "
	if sender.lastText() != want {
		t.Fatalf("text=%q", sender.lastText())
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

func TestSendChangeScheduledAtMsgSkipsWhenCounterpartLineWorksIDMissing(t *testing.T) {
	meeting, pairing, claims := newNotifyFixture(mentorLineWorksID, "")
	ctrl := gomock.NewController(t)
	meetingRepo := mock.NewMockMeetingRepository(ctrl)
	pairingRepo := mock.NewMockPairingRepository(ctrl)
	msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
	meetingRepo.EXPECT().GetByUUID(meeting.UUID).Return(meeting, nil)
	pairingRepo.EXPECT().Get(pairing.ID).Return(pairing, nil)

	sender := &fakeSender{}
	uc := New(sender, msgRepo, meetingRepo, pairingRepo)
	if err := uc.SendChangeScheduledAtMsg(context.Background(), claims, meeting.UUID); err != nil {
		t.Fatal(err)
	}
	if sender.joinedIDs() != "" {
		t.Fatalf("ids=%s", sender.joinedIDs())
	}
}

func TestSendChangeScheduledAtMsgRoutesToCounterpart(t *testing.T) {
	meeting, pairing, mentorClaims := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
	content := "日"
	cases := []struct {
		name    string
		claims  *auth.CustomClaims
		wantIDs string
	}{
		{
			name:    "メンター操作はメンティーのみ",
			claims:  mentorClaims,
			wantIDs: menteeLineWorksID,
		},
		{
			name: "メンティー操作はメンターのみ",
			claims: &auth.CustomClaims{
				UserID: pairing.MenteeID,
				UUID:   pairing.Mentee.UUID.String(),
				Name:   "メンティー花子",
				Email:  "m@example.com",
			},
			wantIDs: mentorLineWorksID,
		},
		{
			name:    "当事者以外は送信しない",
			claims:  &auth.CustomClaims{UUID: uuid.NewString(), Name: "管理者", Email: "admin@example.com"},
			wantIDs: "",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			meetingRepo := mock.NewMockMeetingRepository(ctrl)
			pairingRepo := mock.NewMockPairingRepository(ctrl)
			msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
			meetingRepo.EXPECT().GetByUUID(meeting.UUID).Return(meeting, nil)
			pairingRepo.EXPECT().Get(pairing.ID).Return(pairing, nil)
			if tt.wantIDs != "" {
				msgRepo.EXPECT().GetLineWorksMessageByKind(gomock.Any(), valueobject.LineWorksMessageKindSetImplementDate).
					Return(&entity.LineWorksMessageSetting{Content: content}, nil)
			}
			sender := &fakeSender{}
			uc := New(sender, msgRepo, meetingRepo, pairingRepo)
			if err := uc.SendChangeScheduledAtMsg(context.Background(), tt.claims, meeting.UUID); err != nil {
				t.Fatal(err)
			}
			if sender.joinedIDs() != tt.wantIDs {
				t.Fatalf("ids=%s want=%s", sender.joinedIDs(), tt.wantIDs)
			}
		})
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
	msgRepo.EXPECT().GetLineWorksMessageByKind(gomock.Any(), valueobject.LineWorksMessageKindCreateMeetingByManual).
		Return(&entity.LineWorksMessageSetting{Content: "作成"}, nil)

	sender := &fakeSender{}
	uc := New(sender, msgRepo, meetingRepo, pairingRepo)
	menteeClaims := &auth.CustomClaims{
		UserID: pairing.MenteeID,
		UUID:   pairing.Mentee.UUID.String(),
		Name:   "メンティー花子",
		Email:  "m@example.com",
	}
	if err := uc.SendCreateMeetingMsgs(context.Background(), menteeClaims, []uuid.UUID{menteeMade.UUID}); err != nil {
		t.Fatal(err)
	}
	if sender.joinedIDs() != mentorLineWorksID || sender.lastText() != "作成" {
		t.Fatalf("ids=%s text=%q", sender.joinedIDs(), sender.lastText())
	}
}

func TestSendClearScheduledAtMsgRoutesToCounterpart(t *testing.T) {
	meeting, pairing, mentorClaims := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
	meeting.ScheduledAt = time.Time{}
	content := roleBlockTemplate
	cases := []struct {
		name    string
		claims  *auth.CustomClaims
		wantIDs string
	}{
		{
			name:    "メンター操作はメンティーのみ",
			claims:  mentorClaims,
			wantIDs: menteeLineWorksID,
		},
		{
			name: "メンティー操作はメンターのみ",
			claims: &auth.CustomClaims{
				UserID: pairing.MenteeID,
				UUID:   pairing.Mentee.UUID.String(),
				Name:   "メンティー花子",
				Email:  "m@example.com",
			},
			wantIDs: mentorLineWorksID,
		},
		{
			name:    "当事者以外は送信しない",
			claims:  &auth.CustomClaims{UUID: uuid.NewString(), Name: "管理者", Email: "admin@example.com"},
			wantIDs: "",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			meetingRepo := mock.NewMockMeetingRepository(ctrl)
			pairingRepo := mock.NewMockPairingRepository(ctrl)
			msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
			meetingRepo.EXPECT().GetByUUID(meeting.UUID).Return(meeting, nil)
			pairingRepo.EXPECT().Get(pairing.ID).Return(pairing, nil)
			if tt.wantIDs != "" {
				msgRepo.EXPECT().GetLineWorksMessageByKind(gomock.Any(), valueobject.LineWorksMessageKindClearImplementDate).
					Return(&entity.LineWorksMessageSetting{Content: content}, nil)
			}
			sender := &fakeSender{}
			uc := New(sender, msgRepo, meetingRepo, pairingRepo)
			if err := uc.SendClearScheduledAtMsg(context.Background(), tt.claims, meeting.UUID); err != nil {
				t.Fatal(err)
			}
			if sender.joinedIDs() != tt.wantIDs {
				t.Fatalf("ids=%s want=%s", sender.joinedIDs(), tt.wantIDs)
			}
		})
	}
}

func TestSendClearImplementedAtCutsRoleBlocks(t *testing.T) {
	meeting, pairing, mentorClaims := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
	meeting.ScheduledAt = time.Time{}
	ctrl := gomock.NewController(t)
	meetingRepo := mock.NewMockMeetingRepository(ctrl)
	pairingRepo := mock.NewMockPairingRepository(ctrl)
	msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
	expectSingleLoad(meetingRepo, pairingRepo, msgRepo, meeting, pairing, valueobject.LineWorksMessageKindClearImplementDate, roleBlockTemplate, 1, 1)

	sender := &fakeSender{}
	uc := New(sender, msgRepo, meetingRepo, pairingRepo)
	if err := uc.SendClearScheduledAtMsg(context.Background(), mentorClaims, meeting.UUID); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(sender.textByUserID(menteeLineWorksID)); got != "メンティー向け" {
		t.Fatalf("text=%q", got)
	}
}

func TestEmbedMessageTemplateNilImplementedAt(t *testing.T) {
	meeting, pairing, claims := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
	meeting.ScheduledAt = time.Time{}
	uc := New(nil, nil, nil, nil)
	got := uc.embededdingMessageTemplate("[year]/[month]/[day]", claims, meeting, pairing, true)
	if got != "//" {
		t.Fatalf("got %q", got)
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

	t.Run("複数件の面談取得失敗", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		meetingRepo := mock.NewMockMeetingRepository(ctrl)
		meetingRepo.EXPECT().GetByUUIDs([]uuid.UUID{meeting.UUID}).Return(nil, errors.New("db"))
		uc := New(&fakeSender{}, mock.NewMockLineWorksMessageSettingRepository(ctrl), meetingRepo, mock.NewMockPairingRepository(ctrl))
		if err := uc.SendCreateMeetingMsgs(ctx, claims, []uuid.UUID{meeting.UUID}); err == nil || !strings.Contains(err.Error(), "ミーティングの取得に失敗しました") {
			t.Fatal(err)
		}
	})

	t.Run("片側の役割ブロックでも送信できる", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		meetingRepo := mock.NewMockMeetingRepository(ctrl)
		pairingRepo := mock.NewMockPairingRepository(ctrl)
		msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
		meetingRepo.EXPECT().GetByUUID(meeting.UUID).Return(meeting, nil).Times(2)
		pairingRepo.EXPECT().Get(pairing.ID).Return(pairing, nil)
		msgRepo.EXPECT().GetLineWorksMessageByKind(gomock.Any(), valueobject.LineWorksMessageKindCreateMeetingByManual).
			Return(&entity.LineWorksMessageSetting{Content: "{#mentor}メンターのみ{/mentor}"}, nil)
		sender := &fakeSender{}
		uc := New(sender, msgRepo, meetingRepo, pairingRepo)
		system := &auth.CustomClaims{UUID: uuid.NewString(), Name: "システム", Email: "system"}
		if err := uc.SendCreateMeetingMsg(ctx, system, meeting.UUID); err != nil {
			t.Fatal(err)
		}
		if sender.joinedIDs() == "" {
			t.Fatal("expected send")
		}
	})
}

func TestSkipWhenNotifyDisabled(t *testing.T) {
	t.Run("提出はメンターがオフなら送らない", func(t *testing.T) {
		meeting, pairing, claims := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
		pairing.Mentor.NotifySubmitEnabled = false
		ctrl := gomock.NewController(t)
		meetingRepo := mock.NewMockMeetingRepository(ctrl)
		pairingRepo := mock.NewMockPairingRepository(ctrl)
		msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
		meetingRepo.EXPECT().GetByUUID(meeting.UUID).Return(meeting, nil)
		pairingRepo.EXPECT().Get(pairing.ID).Return(pairing, nil)

		sender := &fakeSender{}
		uc := New(sender, msgRepo, meetingRepo, pairingRepo)
		if err := uc.SendSubmitMsg(context.Background(), claims, meeting.UUID); err != nil {
			t.Fatal(err)
		}
		if sender.joinedIDs() != "" {
			t.Fatalf("ids=%s", sender.joinedIDs())
		}
	})

	t.Run("未提出はメンティーがオフなら送らない", func(t *testing.T) {
		meeting, pairing, claims := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
		pairing.Mentee.NotifyRemindEnabled = false
		ctrl := gomock.NewController(t)
		meetingRepo := mock.NewMockMeetingRepository(ctrl)
		pairingRepo := mock.NewMockPairingRepository(ctrl)
		msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
		meetingRepo.EXPECT().GetByUUID(meeting.UUID).Return(meeting, nil)
		pairingRepo.EXPECT().Get(pairing.ID).Return(pairing, nil)

		sender := &fakeSender{}
		uc := New(sender, msgRepo, meetingRepo, pairingRepo)
		if err := uc.SendUnsubmittedMsg(context.Background(), claims, meeting.UUID); err != nil {
			t.Fatal(err)
		}
		if sender.joinedIDs() != "" {
			t.Fatalf("ids=%s", sender.joinedIDs())
		}
	})

	t.Run("面談作成の自動送信はオフの相手へ送らない", func(t *testing.T) {
		meeting, pairing, _ := newNotifyFixture(mentorLineWorksID, menteeLineWorksID)
		pairing.Mentor.NotifyCreateMeetingEnabled = false
		ctrl := gomock.NewController(t)
		meetingRepo := mock.NewMockMeetingRepository(ctrl)
		pairingRepo := mock.NewMockPairingRepository(ctrl)
		msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
		meetingRepo.EXPECT().GetByUUID(meeting.UUID).Return(meeting, nil).Times(2)
		pairingRepo.EXPECT().Get(pairing.ID).Return(pairing, nil)
		msgRepo.EXPECT().GetLineWorksMessageByKind(gomock.Any(), valueobject.LineWorksMessageKindCreateMeetingByManual).
			Return(&entity.LineWorksMessageSetting{Content: "作成"}, nil)

		sender := &fakeSender{}
		uc := New(sender, msgRepo, meetingRepo, pairingRepo)
		system := &auth.CustomClaims{UUID: uuid.NewString(), Name: "システム", Email: "system"}
		if err := uc.SendCreateMeetingMsg(context.Background(), system, meeting.UUID); err != nil {
			t.Fatal(err)
		}
		if sender.joinedIDs() != menteeLineWorksID {
			t.Fatalf("ids=%s", sender.joinedIDs())
		}
	})
}
