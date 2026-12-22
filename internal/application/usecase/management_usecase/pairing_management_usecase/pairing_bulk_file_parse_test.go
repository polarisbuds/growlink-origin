package pairing_mng_usecase

import (
	"errors"
	"testing"
)

func TestParseBulkPairFile_CSVEmpty(t *testing.T) {
	t.Parallel()
	_, err := parseBulkPairFile([]byte(""), "csv")
	assertFormatError(t, err, "ファイルが空です")
}

func TestParseBulkPairFile_JSONInvalid(t *testing.T) {
	t.Parallel()
	_, err := parseBulkPairFile([]byte("{"), "json")
	assertFormatError(t, err, "JSONの形式が正しくありません")
}

func TestParseBulkPairFile_JSONObjectMentorRejected(t *testing.T) {
	t.Parallel()
	data := []byte(`[{"mentor":{"name":"Alice"},"mentees":["Bob"]}]`)
	_, err := parseBulkPairFile(data, "json")
	assertFormatError(t, err, "mentor と mentees が必要です")
}

func TestParseBulkPairFile_JSONWithSharers(t *testing.T) {
	t.Parallel()
	data := []byte(`[{"mentor":"Alice","mentees":["Bob"],"sharers":["Carol"]}]`)
	groups, err := parseBulkPairFile(data, "json")
	if err != nil {
		t.Fatal(err)
	}
	if len(groups[0].Sharers) != 1 || groups[0].Sharers[0].Name != "Carol" {
		t.Fatalf("groups = %+v", groups)
	}
}

func TestParseBulkPairFile_CSVValid(t *testing.T) {
	t.Parallel()
	data := []byte("mentor,mentee\nAlice,Bob\n")
	groups, err := parseBulkPairFile(data, "csv")
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 || groups[0].Mentor.Name != "Alice" || len(groups[0].Mentees) != 1 {
		t.Fatalf("groups = %+v", groups)
	}
}

func assertFormatError(t *testing.T, err error, contains string) {
	t.Helper()
	var formatErr *PairingBulkFormatError
	if !errors.As(err, &formatErr) {
		t.Fatalf("err = %v", err)
	}
	if formatErr.Message != contains {
		t.Fatalf("message = %q", formatErr.Message)
	}
}
