package template_mng_usecase

import (
	"context"
	"fmt"
	"log/slog"

	inputmodel "growlink/internal/application/model/input_model"
	repository_interface "growlink/internal/domain/interface/repository"
	logutils "growlink/internal/shared/logUtils"
)

type TemplateCopier struct {
	templateRepo repository_interface.TemplateRepository
	topicRepo    repository_interface.TopicRepository
	creator      *TemplateCreator
}

func NewTemplateCopier(templateRepo repository_interface.TemplateRepository, topicRepo repository_interface.TopicRepository) *TemplateCopier {
	return &TemplateCopier{
		templateRepo: templateRepo,
		topicRepo:    topicRepo,
		creator:      NewTemplateCreator(templateRepo, topicRepo),
	}
}

func (uc *TemplateCopier) CopyTemplate(sourceID uint, newTitle string, newCreatorID uint) (err error) {
	const op = "template_mng_usecase.CopyTemplate"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("template_id", uint64(sourceID)),
		slog.Uint64("operator_user_id", uint64(newCreatorID)),
	)
	defer func() {
		done(err)
	}()
	src, err := uc.templateRepo.Get(sourceID)
	if err != nil {
		return fmt.Errorf("テンプレートの取得に失敗しました: %w", err)
	}
	in := inputmodel.TemplateInput{
		Title:       newTitle,
		Description: src.Description,
	}
	for _, t := range src.Topics {
		in.Topics = append(in.Topics, inputmodel.TopicInput{
			DisplayNo:   t.DisplayNo,
			Question:    t.Question,
			Description: t.Description,
			IsRequire:   t.IsRequire,
		})
	}
	return uc.creator.CreateTemplate(in, newCreatorID)
}
