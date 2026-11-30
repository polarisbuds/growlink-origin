package log_usecase

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
)

type LogUsecase struct {
	logRepository repository_interface.LogRepository
	tickets       map[string]entity.DownloadTicket
	mu            sync.Mutex
}

func NewLogUsecase(logRepo repository_interface.LogRepository) *LogUsecase {
	return &LogUsecase{
		logRepository: logRepo,
		tickets:       make(map[string]entity.DownloadTicket),
	}
}

func (uc *LogUsecase) ListDates(ctx context.Context, types []string) ([]string, error) {
	prefixes, err := normalizeTypes(types)
	if err != nil {
		return nil, err
	}
	names, err := uc.logRepository.ListByFilter(ctx, prefixes, time.Time{}, time.Time{})
	if err != nil {
		return nil, wrapRepo(err)
	}
	return datesFromNames(names), nil
}

func (uc *LogUsecase) Issue(ctx context.Context, userUUID string, in IssueInput) (*IssueResult, error) {
	filter, err := buildIssue(in)
	if err != nil {
		return nil, err
	}
	names, err := uc.logRepository.ListByFilter(ctx, filter.types, filter.from, filter.to)
	if err != nil {
		return nil, wrapRepo(err)
	}
	if len(names) == 0 {
		return nil, notFound("対象のログファイルが見つかりません")
	}
	return uc.issueTicket(userUUID, filter), nil
}

func (uc *LogUsecase) LookupTicket(ctx context.Context, key, userUUID string) (entity.DownloadTicket, error) {
	if err := ctx.Err(); err != nil {
		return entity.DownloadTicket{}, err
	}
	return uc.lookupTicket(key, userUUID)
}

func (uc *LogUsecase) Stream(ctx context.Context, writer io.Writer, flush func(), key, userUUID string) error {
	ticket, err := uc.lookupTicket(key, userUUID)
	if err != nil {
		return err
	}
	if !knownKind(ticket.Kind) {
		return badRequest("不明なダウンロード種別です")
	}
	names, err := uc.logRepository.ListByFilter(ctx, ticket.Types, ticket.From, ticket.To)
	if err != nil {
		return wrapRepo(err)
	}
	if len(names) == 0 {
		return notFound("対象のログファイルが見つかりません")
	}
	if err := uc.streamZip(ctx, writer, flush, names, ticket.Password); err != nil {
		return fmt.Errorf("ログファイルの暗号圧縮に失敗しました: %w", err)
	}
	uc.deleteTicket(key)
	return nil
}

func knownKind(kind entity.DownloadKind) bool {
	return kind == entity.DownloadKindAll || kind == entity.DownloadKindDate || kind == entity.DownloadKindRange
}
