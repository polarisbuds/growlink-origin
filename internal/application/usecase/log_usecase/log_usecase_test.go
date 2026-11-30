package log_usecase

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"growlink/internal/domain/entity"
)

type mockLogRepo struct {
	listFn func(ctx context.Context, prefixes []string, from, to time.Time) ([]string, error)
	openFn func(ctx context.Context, name string) (io.ReadCloser, error)
}

func (m *mockLogRepo) ListByFilter(ctx context.Context, prefixes []string, from, to time.Time) ([]string, error) {
	if m.listFn != nil {
		return m.listFn(ctx, prefixes, from, to)
	}
	return nil, nil
}

func (m *mockLogRepo) Open(ctx context.Context, name string) (io.ReadCloser, error) {
	if m.openFn != nil {
		return m.openFn(ctx, name)
	}
	return io.NopCloser(strings.NewReader("log line\n")), nil
}

func (m *mockLogRepo) Close() error { return nil }

func TestListDates(t *testing.T) {
	repo := &mockLogRepo{
		listFn: func(ctx context.Context, prefixes []string, from, to time.Time) ([]string, error) {
			return []string{"panic-20261202.log", "application-20261201.log"}, nil
		},
	}
	uc := NewLogUsecase(repo)
	dates, err := uc.ListDates(context.Background(), []string{"panic", "application"})
	if err != nil {
		t.Fatal(err)
	}
	if len(dates) != 2 || dates[0] != "2026-12-02" || dates[1] != "2026-12-01" {
		t.Fatalf("dates = %v", dates)
	}
	if _, err := uc.ListDates(context.Background(), nil); err == nil || !IsBadRequest(err) {
		t.Fatal("expected bad request for empty types")
	}
}

func TestIssue(t *testing.T) {
	repo := &mockLogRepo{
		listFn: func(ctx context.Context, prefixes []string, from, to time.Time) ([]string, error) {
			if len(prefixes) == 0 {
				return nil, nil
			}
			return []string{"access-20261201.log"}, nil
		},
	}
	uc := NewLogUsecase(repo)
	ctx := context.Background()

	all, err := uc.Issue(ctx, "user-1", IssueInput{Mode: "all", Types: []string{"access", "access"}})
	if err != nil {
		t.Fatal(err)
	}
	if all.Filename != "growlink-logs-all.zip" || len(all.Password) != passwordLen || all.DownloadKey == "" {
		t.Fatalf("all result = %+v", all)
	}

	day, err := uc.Issue(ctx, "user-1", IssueInput{Mode: "date", Date: "2026-12-01", Types: []string{"access"}})
	if err != nil {
		t.Fatal(err)
	}
	if day.Filename != "growlink-logs-20261201.zip" {
		t.Fatalf("date filename = %s", day.Filename)
	}

	span, err := uc.Issue(ctx, "user-1", IssueInput{
		Mode: "range", From: "2026-12-01", To: "2026-12-03", Types: []string{"audit"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if span.Filename != "growlink-logs-20261201-20261203.zip" {
		t.Fatalf("range filename = %s", span.Filename)
	}

	if _, err := uc.Issue(ctx, "user-1", IssueInput{Mode: "date", Date: "bad", Types: []string{"access"}}); !IsBadRequest(err) {
		t.Fatal("expected bad date")
	}
	if _, err := uc.Issue(ctx, "user-1", IssueInput{
		Mode: "range", From: "2026-12-03", To: "2026-12-01", Types: []string{"access"},
	}); !IsBadRequest(err) {
		t.Fatal("expected inverted range")
	}
	if _, err := uc.Issue(ctx, "user-1", IssueInput{Mode: "all", Types: []string{"audio"}}); !IsBadRequest(err) {
		t.Fatal("expected unknown type")
	}

	empty := &mockLogRepo{
		listFn: func(ctx context.Context, prefixes []string, from, to time.Time) ([]string, error) {
			return []string{}, nil
		},
	}
	if _, err := NewLogUsecase(empty).Issue(ctx, "user-1", IssueInput{Mode: "all", Types: []string{"panic"}}); !IsNotFound(err) {
		t.Fatal("expected not found")
	}

	repoErr := &mockLogRepo{
		listFn: func(ctx context.Context, prefixes []string, from, to time.Time) ([]string, error) {
			return nil, errors.New("io")
		},
	}
	if _, err := NewLogUsecase(repoErr).Issue(ctx, "user-1", IssueInput{Mode: "all", Types: []string{"panic"}}); err == nil {
		t.Fatal("expected repo error")
	}
}

func TestLookupAndStream(t *testing.T) {
	repo := &mockLogRepo{
		listFn: func(ctx context.Context, prefixes []string, from, to time.Time) ([]string, error) {
			return []string{"application-20261201.log"}, nil
		},
	}
	uc := NewLogUsecase(repo)
	res, err := uc.Issue(context.Background(), "user-1", IssueInput{Mode: "all", Types: []string{"application"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := uc.LookupTicket(context.Background(), res.DownloadKey, "user-2"); !IsBadRequest(err) {
		t.Fatal("expected wrong user")
	}

	var buf bytes.Buffer
	if err := uc.Stream(context.Background(), &buf, nil, res.DownloadKey, "user-1"); err != nil {
		t.Fatal(err)
	}
	if buf.Len() == 0 {
		t.Fatal("expected zip bytes")
	}
	if _, err := uc.LookupTicket(context.Background(), res.DownloadKey, "user-1"); !IsNotFound(err) {
		t.Fatal("ticket should be consumed")
	}

	uc.tickets["bad-kind"] = entity.DownloadTicket{
		Key:       "bad-kind",
		UserUUID:  "user-1",
		Kind:      entity.DownloadKind(99),
		Types:     []string{"application"},
		ExpiresAt: time.Now().Add(time.Minute),
	}
	if err := uc.Stream(context.Background(), &buf, nil, "bad-kind", "user-1"); !IsBadRequest(err) {
		t.Fatal("expected unknown kind")
	}
}
