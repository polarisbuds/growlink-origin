package remind_settings_usecase

import (
	"context"
	"fmt"
	outputmodel "growlink/internal/application/model/output_model"
	repository_interface "growlink/internal/domain/interface/repository"
	logutils "growlink/internal/shared/logUtils"
	"strings"
)

type RemindSettings struct {
	settingsRepo repository_interface.SystemSettingsRepository
	changed      chan any
}

func NewRemindSettings(settingsRepo repository_interface.SystemSettingsRepository, changed chan any) *RemindSettings {
	return &RemindSettings{settingsRepo: settingsRepo, changed: changed}
}

func (uc *RemindSettings) Changed() <-chan any {
	return uc.changed
}

func (uc *RemindSettings) notifyChanged() {
	select {
	case uc.changed <- struct{}{}:
	default:
	}
}

func (uc *RemindSettings) Get() (ret0 *outputmodel.RemindSettingsOutput, err error) {
	const op = "remind_settings_usecase.Get"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op)
	defer func() {
		done(err)
	}()
	s, err := uc.settingsRepo.GetSingleton()
	if err != nil {
		return nil, err
	}
	startWeek := s.NotifyStartWeek
	if startWeek < 1 {
		startWeek = 1
	}

	notifyTime := s.NotifyTime
	if notifyTime == "" {
		notifyTime = "09:00"
	}
	return &outputmodel.RemindSettingsOutput{
		NotifyStartWeek:   startWeek,
		NotifyTime:        notifyTime,
		NotifyAtMonday:    s.NotifyAtMonday,
		NotifyAtTuesday:   s.NotifyAtTuesday,
		NotifyAtWednesday: s.NotifyAtWednesday,
		NotifyAtThursday:  s.NotifyAtThursday,
		NotifyAtFriday:    s.NotifyAtFriday,
	}, nil
}

type UpdateRemindInput struct {
	NotifyStartWeek   int    `json:"notifyStartWeek"`
	NotifyTime        string `json:"notifyTime"`
	NotifyAtMonday    bool   `json:"notifyAtMonday"`
	NotifyAtTuesday   bool   `json:"notifyAtTuesday"`
	NotifyAtWednesday bool   `json:"notifyAtWednesday"`
	NotifyAtThursday  bool   `json:"notifyAtThursday"`
	NotifyAtFriday    bool   `json:"notifyAtFriday"`
}

func (uc *RemindSettings) Update(input UpdateRemindInput) (err error) {
	const op = "remind_settings_usecase.Update"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op)
	defer func() {
		done(err)
	}()
	if !strings.Contains(input.NotifyTime, ":") {
		return fmt.Errorf("時刻の形式が不正です")
	}
	if input.NotifyStartWeek < 1 || input.NotifyStartWeek > 5 {
		return fmt.Errorf("送信開始週は １週目 〜 ５週目 で指定してください")
	}
	s, err := uc.settingsRepo.GetSingleton()
	if err != nil {
		return err
	}
	s.NotifyStartWeek = input.NotifyStartWeek
	s.NotifyAtMonday = input.NotifyAtMonday
	s.NotifyAtTuesday = input.NotifyAtTuesday
	s.NotifyAtWednesday = input.NotifyAtWednesday
	s.NotifyAtThursday = input.NotifyAtThursday
	s.NotifyAtFriday = input.NotifyAtFriday
	s.NotifyTime = input.NotifyTime
	if err := uc.settingsRepo.Update(s); err != nil {
		return fmt.Errorf("システム設定の変更に失敗しました: %w", err)
	}
	uc.notifyChanged()
	return nil
}
