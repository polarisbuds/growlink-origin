package pairing_usecase

import (
	"context"
	"fmt"
	repository_interface "growlink/internal/domain/interface/repository"
	logutils "growlink/internal/shared/logUtils"
	"log/slog"
)

type PairingCreatorUsecase struct {
	pairingRepo repository_interface.PairingRepository
	userRepo    repository_interface.UserRepository
}

func NewPairingCreatorUsecase(pairingRepo repository_interface.PairingRepository, userRepo repository_interface.UserRepository) *PairingCreatorUsecase {
	return &PairingCreatorUsecase{
		pairingRepo: pairingRepo,
		userRepo:    userRepo,
	}
}

func (uc *PairingCreatorUsecase) PairingCreator(menteeID, mentorID uint) (err error) {
	const op = "pairing_usecase.PairingCreator"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("mentee_user_id", uint64(menteeID)),
		slog.Uint64("mentor_user_id", uint64(mentorID)),
	)
	defer func() {
		done(err)
	}()
	_, err = uc.pairingRepo.CreatePairing(menteeID, mentorID, 0)
	if err != nil {
		return fmt.Errorf("ペアリングの作成に失敗しました: %w", err)
	}
	return nil
}
