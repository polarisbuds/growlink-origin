package repository_interface

import (
	"growlink/internal/domain/entity"

	"github.com/google/uuid"
)

//go:generate go tool mockgen -typed -source=$GOFILE -destination=mock/mock_$GOFILE -package=mock

type PairingRepository interface {
	CreatePairing(menteeID, mentorID, createdByUserID uint) (*entity.Pairing, error)
	CreatePairings(pairs []entity.Pairing) error
	CreatePairingsWithSharers(pairs []entity.Pairing, sharerUserIDs [][]uint) error
	CreateTemporaryPairing(menteeID, mentorID, createdByUserID uint) (*entity.Pairing, error)
	BreakPairing(pairingID uint) error
	BreakPairings(pairingID ...uint) error
	BreakAllMenteePairing(mentorID uint) error
	GetAll() ([]entity.Pairing, error)
	GetAllExTemporary() ([]entity.Pairing, error)
	GetAllContainDeleted() ([]entity.Pairing, error)
	Get(pairingID uint) (*entity.Pairing, error)
	GetByIDs(pairingIDs []uint) ([]entity.Pairing, error)
	GetByUUID(pairingUUID uuid.UUID) (*entity.Pairing, error)
	GetByUUIDs(pairingUUIDs []string) ([]entity.Pairing, error)
	GetByMenteeID(menteeID uint) ([]entity.Pairing, error)
	GetByMenteeIDContainsTemporaryPair(menteeID uint) ([]entity.Pairing, error)
	GetByMenteeIDs(menteeIDs []uint) ([]entity.Pairing, error)
	GetByMentorID(mentorID uint) (mentees []entity.Pairing, err error)
	GetByMentorIDContainsTemporaryPair(mentorID uint) (mentees []entity.Pairing, err error)
	GetPairingIDsBySharerUserID(userID uint) ([]uint, error)
	UpdatePairing(pairingID, mentorID, menteeID uint) error
	ListSharersByPairingID(pairingID uint) ([]entity.PairingSharer, error)
	ReplaceSharers(pairingID uint, userIDs []uint) error
}
