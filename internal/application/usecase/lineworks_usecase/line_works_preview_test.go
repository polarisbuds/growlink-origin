package lineworks_usecase

import (
	"strings"
	"testing"

	"growlink/internal/domain/entity"
	"growlink/internal/domain/interface/repository/mock"
	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

func newPreviewUsecase(t *testing.T, kind valueobject.LineWorksMessageKind) (*LineWorksUsecase, string) {
	t.Helper()
	ctrl := gomock.NewController(t)
	msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
	id := uuid.New()
	msgRepo.EXPECT().GetByUUID(id).Return(&entity.LineWorksMessageSetting{UUID: id, Kind: kind}, nil).AnyTimes()
	return New(nil, msgRepo, nil, nil), id.String()
}

func TestPreviewMessageUsesSendEmbedding(t *testing.T) {
	uc, id := newPreviewUsecase(t, valueobject.LineWorksMessageKindSubmit)
	got, err := uc.PreviewMessage(LineWorksMessagePreviewInput{
		UUID:     id,
		Content:  "[mentor] [mentee] [upd_name] [upd_mail] [year]/[month]/[day]",
		Audience: "mentor",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.CutFailed {
		t.Fatal("cutFailed")
	}
	if !strings.Contains(got.Text, "メンタ 太郎") || !strings.Contains(got.Text, "メンティ 花子") {
		t.Fatalf("names: %s", got.Text)
	}
	if !strings.Contains(got.Text, "更新 次郎") || !strings.Contains(got.Text, "jiro.boss@example.com") {
		t.Fatalf("updater: %s", got.Text)
	}
}

func TestPreviewMessageCutsRoleBlock(t *testing.T) {
	for _, kind := range []valueobject.LineWorksMessageKind{
		valueobject.LineWorksMessageKindCreateMeetingByManual,
		valueobject.LineWorksMessageKindCreateMeetingByAuto,
	} {
		uc, id := newPreviewUsecase(t, kind)
		content := "{#mentor}\nメンターへ [mentor]\n{/mentor}\n{#mentee}\nメンティーへ [mentee]\n{/mentee}"
		mentor, err := uc.PreviewMessage(LineWorksMessagePreviewInput{
			UUID: id, Content: content, Audience: "mentor",
		})
		if err != nil {
			t.Fatal(err)
		}
		if mentor.CutFailed || strings.Contains(mentor.Text, "メンティーへ") || !strings.Contains(mentor.Text, "メンタ 太郎") {
			t.Fatalf("kind %d mentor view: %#v", kind, mentor)
		}
		mentee, err := uc.PreviewMessage(LineWorksMessagePreviewInput{
			UUID: id, Content: content, Audience: "mentee",
		})
		if err != nil {
			t.Fatal(err)
		}
		if mentee.CutFailed || strings.Contains(mentee.Text, "メンターへ") || !strings.Contains(mentee.Text, "メンティ 花子") {
			t.Fatalf("kind %d mentee view: %#v", kind, mentee)
		}
	}
}

func TestPreviewMessageMentorOnlyBlock(t *testing.T) {
	uc, id := newPreviewUsecase(t, valueobject.LineWorksMessageKindClearImplementDate)
	got, err := uc.PreviewMessage(LineWorksMessagePreviewInput{
		UUID: id, Content: "{#mentor}メンターのみ表示部{/mentor}", Audience: "mentor",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.CutFailed || !strings.Contains(got.Text, "メンターのみ表示部") {
		t.Fatalf("want mentor-only preview: %#v", got)
	}
}

func TestPreviewMessageNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	msgRepo := mock.NewMockLineWorksMessageSettingRepository(ctrl)
	msgRepo.EXPECT().GetByUUID(gomock.Any()).Return(nil, nil)
	uc := New(nil, msgRepo, nil, nil)
	if _, err := uc.PreviewMessage(LineWorksMessagePreviewInput{UUID: uuid.NewString(), Audience: "mentor"}); err == nil {
		t.Fatal("expected not found error")
	}
}
