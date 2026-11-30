package log_usecase

import (
	"fmt"
	"regexp"
	"sort"
	"time"

	"growlink/internal/domain/entity"
)

const (
	modeAll   = "all"
	modeDate  = "date"
	modeRange = "range"
)

var (
	allowedTypes = []string{"application", "access", "audit", "panic"}
	logDateRE    = regexp.MustCompile(`^(?:application|access|audit|panic)-(\d{8})`)
)

type IssueInput struct {
	Mode  string   `json:"mode"`
	Date  string   `json:"date"`
	From  string   `json:"from"`
	To    string   `json:"to"`
	Types []string `json:"types"`
}

type IssueResult struct {
	DownloadKey string `json:"downloadKey"`
	Password    string `json:"password"`
	Filename    string `json:"filename"`
}

type issueFilter struct {
	kind     entity.DownloadKind
	from     time.Time
	to       time.Time
	types    []string
	filename string
}

func buildIssue(in IssueInput) (issueFilter, error) {
	types, err := normalizeTypes(in.Types)
	if err != nil {
		return issueFilter{}, err
	}
	switch in.Mode {
	case modeAll:
		return issueFilter{kind: entity.DownloadKindAll, types: types, filename: "growlink-logs-all.zip"}, nil
	case modeDate:
		return buildDateIssue(in.Date, types)
	case modeRange:
		return buildRangeIssue(in.From, in.To, types)
	default:
		return issueFilter{}, badRequest("取得方法が不正です")
	}
}

func buildDateIssue(date string, types []string) (issueFilter, error) {
	day, err := parseDay(date)
	if err != nil {
		return issueFilter{}, err
	}
	return issueFilter{
		kind:     entity.DownloadKindDate,
		from:     day,
		to:       day,
		types:    types,
		filename: fmt.Sprintf("growlink-logs-%s.zip", day.Format("20060102")),
	}, nil
}

func buildRangeIssue(fromRaw, toRaw string, types []string) (issueFilter, error) {
	from, err := parseDay(fromRaw)
	if err != nil {
		return issueFilter{}, err
	}
	to, err := parseDay(toRaw)
	if err != nil {
		return issueFilter{}, err
	}
	if from.After(to) {
		return issueFilter{}, badRequest("開始日は終了日以前にしてください")
	}
	name := fmt.Sprintf("growlink-logs-%s-%s.zip", from.Format("20060102"), to.Format("20060102"))
	return issueFilter{kind: entity.DownloadKindRange, from: from, to: to, types: types, filename: name}, nil
}

func normalizeTypes(types []string) ([]string, error) {
	seen := make(map[string]struct{}, len(types))
	for i := range types {
		seen[types[i]] = struct{}{}
	}
	out := make([]string, 0, len(allowedTypes))
	for i := range allowedTypes {
		if _, ok := seen[allowedTypes[i]]; ok {
			out = append(out, allowedTypes[i])
		}
		delete(seen, allowedTypes[i])
	}
	if len(seen) > 0 {
		return nil, badRequest("ログの種類が不正です")
	}
	if len(out) == 0 {
		return nil, badRequest("ログの種類を1つ以上選択してください")
	}
	return out, nil
}

func parseDay(value string) (time.Time, error) {
	day, err := time.ParseInLocation("2006-01-02", value, time.Local)
	if err != nil {
		return time.Time{}, badRequest("日付の形式が不正です")
	}
	return day, nil
}

func datesFromNames(names []string) []string {
	seen := make(map[string]struct{}, len(names))
	for i := range names {
		m := logDateRE.FindStringSubmatch(names[i])
		if len(m) != 2 {
			continue
		}
		seen[m[1][:4]+"-"+m[1][4:6]+"-"+m[1][6:8]] = struct{}{}
	}
	out := make([]string, len(seen))
	idx := 0
	for date := range seen {
		out[idx] = date
		idx++
	}
	sort.Sort(sort.Reverse(sort.StringSlice(out)))
	return out
}
