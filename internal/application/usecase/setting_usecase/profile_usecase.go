package setting_usecase

import (
	"context"
	"log/slog"

	user_admin_usecase "growlink/internal/application/usecase/management_usecase/user_admin_usecase"
	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"
	logutils "growlink/internal/shared/logUtils"

	"github.com/google/uuid"
)

type ProfileOutput struct {
	ID                              uint    `json:"id"`
	Name                            string  `json:"name"`
	Email                           string  `json:"email"`
	LineWorksID                     string  `json:"lineWorksId"`
	ImageURI                        *string `json:"imageUri"`
	NotifyRemindEnabled             bool    `json:"notifyRemindEnabled"`
	NotifySubmitEnabled             bool    `json:"notifySubmitEnabled"`
	NotifyCancelSubmittedEnabled    bool    `json:"notifyCancelSubmittedEnabled"`
	NotifyCreateMeetingEnabled      bool    `json:"notifyCreateMeetingEnabled"`
	NotifySetImplementDateEnabled   bool    `json:"notifySetImplementDateEnabled"`
	NotifyClearImplementDateEnabled bool    `json:"notifyClearImplementDateEnabled"`
}

type ProfileUpdateInput struct {
	LineWorksID                     string
	NotifyRemindEnabled             *bool
	NotifySubmitEnabled             *bool
	NotifyCancelSubmittedEnabled    *bool
	NotifyCreateMeetingEnabled      *bool
	NotifySetImplementDateEnabled   *bool
	NotifyClearImplementDateEnabled *bool
}

type ProfileUsecase struct {
	userRepo  repository_interface.UserRepository
	redisRepo repository_interface.RedisRepository
}

func NewProfileUsecase(userRepo repository_interface.UserRepository, redisRepo repository_interface.RedisRepository) *ProfileUsecase {
	return &ProfileUsecase{
		userRepo:  userRepo,
		redisRepo: redisRepo,
	}
}

func (uc *ProfileUsecase) GetProfile(userID uint) (ret0 *ProfileOutput, err error) {
	const op = "setting_usecase.GetProfile"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
	)
	defer func() { done(err) }()
	user, err := uc.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}
	return profileOutputFromUser(user), nil
}

func profileOutputFromUser(user *entity.User) *ProfileOutput {
	return &ProfileOutput{
		ID:                              user.ID,
		Name:                            user.Name,
		Email:                           user.Email,
		LineWorksID:                     user.LineWorksID,
		ImageURI:                        user.ImageURI,
		NotifyRemindEnabled:             user.NotifyRemindEnabled,
		NotifySubmitEnabled:             user.NotifySubmitEnabled,
		NotifyCancelSubmittedEnabled:    user.NotifyCancelSubmittedEnabled,
		NotifyCreateMeetingEnabled:      user.NotifyCreateMeetingEnabled,
		NotifySetImplementDateEnabled:   user.NotifySetImplementDateEnabled,
		NotifyClearImplementDateEnabled: user.NotifyClearImplementDateEnabled,
	}
}

func (uc *ProfileUsecase) UpdateProfile(userID uint, in ProfileUpdateInput) error {
	if _, err := uc.userRepo.GetByID(userID); err != nil {
		return err
	}
	if err := user_admin_usecase.ValidateLineWorksLocalID(in.LineWorksID); err != nil {
		return err
	}
	cols := profileUpdateColumns(in)
	return uc.userRepo.UpdateColumns(userID, cols)
}

func profileUpdateColumns(in ProfileUpdateInput) map[string]any {
	cols := map[string]any{
		"line_works_id": in.LineWorksID + valueobject.LINE_WORKS_ID_SUFFIX,
	}
	applyBoolColumn(cols, "notify_remind_enabled", in.NotifyRemindEnabled)
	applyBoolColumn(cols, "notify_submit_enabled", in.NotifySubmitEnabled)
	applyBoolColumn(cols, "notify_cancel_submitted_enabled", in.NotifyCancelSubmittedEnabled)
	applyBoolColumn(cols, "notify_create_meeting_enabled", in.NotifyCreateMeetingEnabled)
	applyBoolColumn(cols, "notify_set_implement_date_enabled", in.NotifySetImplementDateEnabled)
	applyBoolColumn(cols, "notify_clear_implement_date_enabled", in.NotifyClearImplementDateEnabled)
	return cols
}

func applyBoolColumn(cols map[string]any, column string, v *bool) {
	if v != nil {
		cols[column] = *v
	}
}

func (uc *ProfileUsecase) GetByIDForSession(userID uint) (*entity.User, error) {
	return uc.userRepo.GetByID(userID)
}

func (uc *ProfileUsecase) GetUserWithAvatarByID(userID uint) (*entity.User, error) {
	user, err := uc.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}
	uc.userRepo.AttachImageBase64(user)
	return user, nil
}

func (uc *ProfileUsecase) GetUserWithAvatarByUUID(userUUID string) (*entity.User, error) {
	parsed, err := uuid.Parse(userUUID)
	if err != nil {
		return nil, err
	}
	user, err := uc.userRepo.GetByUUID(parsed)
	if err != nil {
		return nil, err
	}
	uc.userRepo.AttachImageBase64(user)
	return user, nil
}
