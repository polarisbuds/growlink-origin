package setting_usecase

import (
	"context"
	"fmt"
	"strings"

	"growlink/internal/domain/entity"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"
)

const avatarIconsMaxBatch = 50

type AvatarIconOutput struct {
	UUID        string  `json:"uuid"`
	ImageBase64 *string `json:"imageBase64"`
}

func (uc *ProfileUsecase) GetAvatarIconByUUID(userUUID string) (*AvatarIconOutput, error) {
	parsed, err := uuid.Parse(userUUID)
	if err != nil {
		return nil, err
	}
	user, err := uc.userRepo.GetByUUID(parsed)
	if err != nil {
		return nil, err
	}
	uc.userRepo.AttachImageBase64(user)
	return &AvatarIconOutput{
		UUID:        user.UUID.String(),
		ImageBase64: user.ImageBase64,
	}, nil
}

func (uc *ProfileUsecase) GetAvatarIconsByUUIDs(requested []string) ([]AvatarIconOutput, error) {
	unique := dedupeUUIDStrings(requested)
	if len(unique) > avatarIconsMaxBatch {
		return nil, fmt.Errorf("uuids must be at most %d", avatarIconsMaxBatch)
	}
	if len(unique) == 0 {
		return []AvatarIconOutput{}, nil
	}
	users, err := uc.userRepo.GetByUUIDs(unique)
	if err != nil {
		return nil, err
	}
	attachImageBase64Parallel(uc.userRepo, users)

	byUUID := make(map[string]*string, len(users))
	for idx := range users {
		u := users[idx]
		byUUID[strings.ToLower(u.UUID.String())] = u.ImageBase64
	}
	out := make([]AvatarIconOutput, len(requested))
	for idx, raw := range requested {
		key := strings.ToLower(strings.TrimSpace(raw))
		out[idx] = AvatarIconOutput{UUID: raw, ImageBase64: byUUID[key]}
	}
	return out, nil
}

func dedupeUUIDStrings(uuids []string) []string {
	seen := make(map[string]struct{}, len(uuids))
	unique := make([]string, 0, len(uuids))
	for idx := range uuids {
		s := strings.TrimSpace(uuids[idx])
		if s == "" {
			continue
		}
		key := strings.ToLower(s)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		unique = append(unique, s)
	}
	return unique
}

func attachImageBase64Parallel(
	repo interface{ AttachImageBase64(user *entity.User) },
	users []entity.User,
) {
	sem := semaphore.NewWeighted(8)
	group := new(errgroup.Group)
	for idx := range users {
		idx := idx
		group.Go(func() error {
			if err := sem.Acquire(context.Background(), 1); err != nil {
				return err
			}
			defer sem.Release(1)
			repo.AttachImageBase64(&users[idx])
			return nil
		})
	}
	_ = group.Wait()
}