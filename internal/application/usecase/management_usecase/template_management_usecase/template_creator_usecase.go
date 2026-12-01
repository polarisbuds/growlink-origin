package template_mng_usecase

import (
	"context"
	"fmt"
	"growlink/internal/application/converter"
	inputmodel "growlink/internal/application/model/input_model"
	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	logutils "growlink/internal/shared/logUtils"
	"log/slog"
)

type TemplateCreator struct {
	templateRepo repository_interface.TemplateRepository
	topicRepo    repository_interface.TopicRepository
}

func NewTemplateCreator(templateRepo repository_interface.TemplateRepository,
	topicRepo repository_interface.TopicRepository) *TemplateCreator {
	return &TemplateCreator{
		templateRepo: templateRepo,
		topicRepo:    topicRepo,
	}
}

func (uc *TemplateCreator) CreateTemplate(input inputmodel.TemplateInput, userID uint) (err error) {
	const op = "template_mng_usecase.CreateTemplate"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
	)
	defer func() {
		done(err)
	}()
	input.Topics = normalizeTopicInputs(input.Topics)
	if err = validateTemplateInput(input); err != nil {
		return err
	}

	template := &entity.Template{
		Title:       input.Title,
		Description: input.Description,
		UserID:      userID,
	}
	if err = uc.templateRepo.Create(template); err != nil {
		return fmt.Errorf("テンプレートの新規作成に失敗しました: %w", err)
	}

	for _, inputTopic := range input.Topics {
		topic := converter.TopicInputToEntity(inputTopic)
		topic.TemplateID = template.ID
		if err = uc.topicRepo.Create(topic); err != nil {
			return fmt.Errorf("トピックの作成に失敗しました: %w", err)
		}
	}
	return nil
}
