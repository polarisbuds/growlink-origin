package setting_usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"growlink/internal/domain/entity"
	redis_entity "growlink/internal/domain/entity/redis"
	logutils "growlink/internal/shared/logUtils"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"
)

const avatarIconsMaxBatch = 50

const avatarIconCacheTTL = 1 * time.Hour

type AvatarIconOutput struct {
	UUID        string  `json:"uuid"`
	ImageBase64 *string `json:"imageBase64"`
}

func avatarIconCacheKey(userUUID string) string {
	return fmt.Sprintf("img:%s", userUUID)
}

func (uc *ProfileUsecase) setAvatarIconCache(ctx context.Context, userUUID, imageName, imageBase64 string) {
	payload := redis_entity.IconCache{
		ImageName:   imageName,
		ImageBase64: imageBase64,
	}
	if err := uc.redisRepo.Set(ctx, avatarIconCacheKey(userUUID), payload, &redis.SetArgs{
		KeepTTL: false,
		TTL:     avatarIconCacheTTL,
	}); err != nil {
		slog.Warn("Base64エンコード済みのアイコンのキャッシュ保存に失敗しました", slog.String("uuid", userUUID))
	}
}

func iconCacheMatchesURI(imageURI *string, cache redis_entity.IconCache) bool {
	if imageURI == nil || *imageURI == "" {
		return false
	}
	return cache.ImageName == *imageURI && cache.ImageBase64 != ""
}

func (uc *ProfileUsecase) getAvatarIconCache(ctx context.Context, userUUID string) (*redis_entity.IconCache, bool) {
	key := avatarIconCacheKey(userUUID)
	exists, err := uc.redisRepo.IsExists(ctx, key)
	if err != nil {
		slog.Warn("アイコンキャッシュの存在確認に失敗しました", slog.String("uuid", userUUID), slog.String("err", err.Error()))
		return nil, false
	}
	if !exists {
		return nil, false
	}
	value, err := uc.redisRepo.Get(ctx, key)
	if err != nil {
		slog.Warn("アイコンキャッシュの取得に失敗しました", slog.String("uuid", userUUID), slog.String("err", err.Error()))
		return nil, false
	}
	var cache redis_entity.IconCache
	if err := json.Unmarshal(value, &cache); err != nil {
		slog.Warn("アイコンキャッシュのJSONデコードに失敗しました", slog.String("uuid", userUUID), slog.String("err", err.Error()))
		return nil, false
	}
	return &cache, true
}

func (uc *ProfileUsecase) getImageEntities(ctx context.Context, uuids ...string) map[string]redis_entity.IconCache {
	imageCacheMap := make(map[string]redis_entity.IconCache, len(uuids))
	for idx := range uuids {
		userUUID := uuids[idx]
		cache, ok := uc.getAvatarIconCache(ctx, userUUID)
		if !ok || cache == nil {
			continue
		}
		imageCacheMap[userUUID] = *cache
	}
	return imageCacheMap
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
	canonical := parsed.String()
	if user.ImageURI == nil || *user.ImageURI == "" {
		return &AvatarIconOutput{
			UUID:        user.UUID.String(),
			ImageBase64: nil,
		}, nil
	}

	ctx := context.Background()
	if cache, ok := uc.getAvatarIconCache(ctx, canonical); ok && iconCacheMatchesURI(user.ImageURI, *cache) {
		img := cache.ImageBase64
		logutils.Info(ctx, logutils.LayerUsecase, "avatar_icons.GetAvatarIconByUUID", "キャッシュからアイコンを取得します", slog.String("uuid", userUUID))
		return &AvatarIconOutput{
			UUID:        user.UUID.String(),
			ImageBase64: &img,
		}, nil
	}

	uc.userRepo.AttachImageBase64(user)
	if user.ImageBase64 != nil {
		uc.setAvatarIconCache(ctx, canonical, *user.ImageURI, *user.ImageBase64)
	}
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
	ctx := context.Background()

	canonicalUUIDs := make([]string, 0, len(unique))
	for idx := range unique {
		parsed, err := uuid.Parse(unique[idx])
		if err != nil {
			continue
		}
		canonicalUUIDs = append(canonicalUUIDs, parsed.String())
	}

	imageCacheMap := uc.getImageEntities(ctx, canonicalUUIDs...)

	users, err := uc.userRepo.GetByUUIDs(unique)
	if err != nil {
		return nil, err
	}

	encodeTargets := make([]entity.User, 0, len(users))
	for idx := range users {
		u := &users[idx]
		if u.ImageURI == nil || *u.ImageURI == "" {
			continue
		}
		cache, ok := imageCacheMap[u.UUID.String()]
		if ok && iconCacheMatchesURI(u.ImageURI, cache) {
			img := cache.ImageBase64
			u.ImageBase64 = &img
			logutils.Info(ctx, logutils.LayerUsecase, "avatar_icons.GetAvatarIconByUUID", "キャッシュからアイコンを取得します", slog.String("uuid", u.UUID.String()))
			continue
		}
		encodeTargets = append(encodeTargets, *u)
	}

	if len(encodeTargets) > 0 {
		attachImageBase64Parallel(uc.userRepo, encodeTargets)
		encodedByUUID := make(map[uuid.UUID]*string, len(encodeTargets))
		for idx := range encodeTargets {
			encoded := &encodeTargets[idx]
			if encoded.ImageBase64 == nil {
				continue
			}
			uc.setAvatarIconCache(ctx, encoded.UUID.String(), *encoded.ImageURI, *encoded.ImageBase64)
			encodedByUUID[encoded.UUID] = encoded.ImageBase64
		}
		for uidx := range users {
			if img, ok := encodedByUUID[users[uidx].UUID]; ok {
				users[uidx].ImageBase64 = img
			}
		}
	}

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
