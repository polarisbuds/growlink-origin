package lineworks_usecase

import (
	"strings"
	"testing"
)

func TestPreviewMessageUsesSendEmbedding(t *testing.T) {
	uc := New(nil, nil, nil, nil)
	got, err := uc.PreviewMessage(LineWorksMessagePreviewInput{
		Title:    "提出",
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
	uc := New(nil, nil, nil, nil)
	content := "{#mentor}\nメンターへ [mentor]\n{/mentor}\n{#mentee}\nメンティーへ [mentee]\n{/mentee}"
	mentor, err := uc.PreviewMessage(LineWorksMessagePreviewInput{
		Title: "面談作成", Content: content, Audience: "mentor",
	})
	if err != nil {
		t.Fatal(err)
	}
	if mentor.CutFailed || strings.Contains(mentor.Text, "メンティーへ") || !strings.Contains(mentor.Text, "メンタ 太郎") {
		t.Fatalf("mentor view: %#v", mentor)
	}
	mentee, err := uc.PreviewMessage(LineWorksMessagePreviewInput{
		Title: "面談作成", Content: content, Audience: "mentee",
	})
	if err != nil {
		t.Fatal(err)
	}
	if mentee.CutFailed || strings.Contains(mentee.Text, "メンターへ") || !strings.Contains(mentee.Text, "メンティ 花子") {
		t.Fatalf("mentee view: %#v", mentee)
	}
}

func TestPreviewMessageMentorOnlyBlock(t *testing.T) {
	uc := New(nil, nil, nil, nil)
	got, err := uc.PreviewMessage(LineWorksMessagePreviewInput{
		Title: "面談日初期化", Content: "{#mentor}メンターのみ表示部{/mentor}", Audience: "mentor",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.CutFailed || !strings.Contains(got.Text, "メンターのみ表示部") {
		t.Fatalf("want mentor-only preview: %#v", got)
	}
}
