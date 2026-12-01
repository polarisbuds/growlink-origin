package repository

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"sort"
	"time"
)

var logNameRE = regexp.MustCompile(`^(application|access|audit|panic)-(\d{8})(?:-.+)?\.log$`)

type logFile struct {
	name   string
	prefix string
	date   string
}

type LogRepository struct {
	root *os.Root
}

func NewLogRepository(dir string) (*LogRepository, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("ログディレクトリのルートが参照できませんでした: %w", err)
	}
	return &LogRepository{root: root}, nil
}

func (repo *LogRepository) Close() error {
	if repo == nil || repo.root == nil {
		return nil
	}
	return repo.root.Close()
}

func (repo *LogRepository) ListByFilter(ctx context.Context, prefixes []string, from, to time.Time) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("ログ一覧の取得に失敗しました: %w", err)
	}
	files, err := repo.scan()
	if err != nil {
		return nil, err
	}
	return filterLogFiles(files, prefixes, from, to), nil
}

func (repo *LogRepository) Open(ctx context.Context, name string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("ログファイルのオープンに失敗しました: %w", err)
	}
	if _, _, ok := parseLogName(name); !ok {
		return nil, fmt.Errorf("許可されていないログファイル名です")
	}
	f, err := repo.root.OpenFile(name, os.O_RDONLY, 0)
	if err != nil {
		return nil, fmt.Errorf("ログファイルを開けませんでした: %w", err)
	}
	return f, nil
}

func (repo *LogRepository) scan() ([]logFile, error) {
	found := []logFile{}
	err := fs.WalkDir(repo.root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != "." {
				return fs.SkipDir
			}
			return nil
		}
		if path != d.Name() {
			return nil
		}
		prefix, date, ok := parseLogName(d.Name())
		if !ok {
			return nil
		}
		found = append(found, logFile{name: d.Name(), prefix: prefix, date: date})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("ログファイルの走査中にエラーが発生しました: %w", err)
	}
	return found, nil
}

func filterLogFiles(files []logFile, prefixes []string, from, to time.Time) []string {
	allowed := prefixSet(prefixes)
	fromKey, toKey := boundKeys(from, to)
	count := 0
	for i := range files {
		if logFileMatches(files[i], allowed, fromKey, toKey) {
			count++
		}
	}
	names := make([]string, count)
	idx := 0
	for i := range files {
		if !logFileMatches(files[i], allowed, fromKey, toKey) {
			continue
		}
		names[idx] = files[i].name
		idx++
	}
	sort.Strings(names)
	return names
}

func prefixSet(prefixes []string) map[string]struct{} {
	allowed := make(map[string]struct{}, len(prefixes))
	for i := range prefixes {
		allowed[prefixes[i]] = struct{}{}
	}
	return allowed
}

func boundKeys(from, to time.Time) (string, string) {
	var fromKey, toKey string
	if !from.IsZero() {
		fromKey = from.Format("20060102")
	}
	if !to.IsZero() {
		toKey = to.Format("20060102")
	}
	return fromKey, toKey
}

func logFileMatches(file logFile, allowed map[string]struct{}, fromKey, toKey string) bool {
	if _, ok := allowed[file.prefix]; !ok {
		return false
	}
	if fromKey != "" && file.date < fromKey {
		return false
	}
	if toKey != "" && file.date > toKey {
		return false
	}
	return true
}

func parseLogName(name string) (prefix, date string, ok bool) {
	m := logNameRE.FindStringSubmatch(name)
	if len(m) != 3 {
		return "", "", false
	}
	return m[1], m[2], true
}
