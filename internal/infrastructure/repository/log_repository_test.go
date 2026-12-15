//go:build integration

package repository

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLogRepository_filterAndOpen(t *testing.T) {
	dir := t.TempDir()
	files := []string{
		"application-20261201.log",
		"access-20261201.log",
		"audit-20261201.log",
		"panic-20261201.log",
		"application-20261201-2026-12-01T18-30-00.000.log",
		"panic-20261130.log",
		"access-20261202.log",
		"readme.txt",
		"other-20261201.log",
	}
	for i := range files {
		if err := os.WriteFile(filepath.Join(dir, files[i]), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	repo, err := NewLogRepository(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	ctx := context.Background()
	allTypes := []string{"application", "access", "audit", "panic"}
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	got, err := repo.ListByFilter(ctx, allTypes, day, day)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 {
		t.Fatalf("day files = %v", got)
	}

	from := time.Date(2026, 11, 30, 0, 0, 0, 0, time.Local)
	to := time.Date(2026, 12, 2, 0, 0, 0, 0, time.Local)
	ranged, err := repo.ListByFilter(ctx, []string{"panic", "access"}, from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(ranged) != 4 {
		t.Fatalf("range files = %v", ranged)
	}

	all, err := repo.ListByFilter(ctx, allTypes, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 7 {
		t.Fatalf("all files = %v", all)
	}

	rc, err := repo.Open(ctx, "panic-20261201.log")
	if err != nil {
		t.Fatal(err)
	}
	_ = rc.Close()

	if _, err := repo.Open(ctx, "readme.txt"); err == nil {
		t.Fatal("expected reject for non-log name")
	}
	if _, err := repo.Open(ctx, "../secret.log"); err == nil {
		t.Fatal("expected reject for traversal name")
	}
}

func TestLogRepository_invalidRoot(t *testing.T) {
	_, err := NewLogRepository(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("expected error for missing directory")
	}
}
