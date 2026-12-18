package repository

import (
	"context"
	"errors"
	"fmt"
	"growlink/internal/domain/entity"
	logutils "growlink/internal/shared/logUtils"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository struct {
	ctx          context.Context
	db, unscoped *gorm.DB
	uploadDir    string
}

func NewUserRepository(ctx context.Context, dp *gorm.DB, uploadDir string) *UserRepository {
	return &UserRepository{ctx: ctx, db: dp, unscoped: dp.Session(&gorm.Session{PropagateUnscoped: true}), uploadDir: uploadDir}
}

func (repo *UserRepository) AttachImageBase64(user *entity.User) {
	const op = "user_repository.AttachImageBase64"
	if user == nil || user.ImageURI == nil || *user.ImageURI == "" {
		return
	}
	dataURL, err := readImageDataURL(repo.uploadDir, *user.ImageURI)
	if err != nil {
		logutils.Warn(repo.ctx, logutils.LayerRepository, op, "ユーザアイコンのBase64変換に失敗しました",
			slog.String("filename", *user.ImageURI),
			slog.String("user_uuid", user.UUID.String()),
			slog.String("err", err.Error()),
		)
		return
	}
	user.ImageBase64 = dataURL
}

func (repo *UserRepository) GetByEmail(email string) (ret0 *entity.User, err error) {
	user, err := gorm.G[entity.User](repo.db).Where("LOWER(email) = ? AND deleted_at IS NULL", email).Order("id ASC").First(repo.ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, fmt.Errorf("メールアドレス指定でのユーザ取得に失敗しました: %w", err)
	}
	return &user, nil
}

func (repo *UserRepository) GetByEmails(emails []string) (ret0 []entity.User, err error) {
	if len(emails) == 0 {
		return []entity.User{}, nil
	}
	users, err := gorm.G[entity.User](repo.db).
		Where("LOWER(email) IN ? AND deleted_at IS NULL", emails).
		Where("hidden = ?", false).
		Order("id ASC").
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("メールアドレス一覧でのユーザ取得に失敗しました: %w", err)
	}
	return users, nil
}

func (repo *UserRepository) GetByNames(names []string) (ret0 []entity.User, err error) {
	if len(names) == 0 {
		return []entity.User{}, nil
	}
	users, err := gorm.G[entity.User](repo.db).
		Where("name IN ?", names).
		Where("hidden = ?", false).
		Order("id ASC").
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("氏名一覧でのユーザ取得に失敗しました: %w", err)
	}
	return users, nil
}

func (repo *UserRepository) Create(user *entity.User) (err error) {
	if user == nil {
		return fmt.Errorf("作成対象のユーザが空です")
	}
	if err = gorm.G[entity.User](repo.db).Create(repo.ctx, user); err != nil {
		return fmt.Errorf("ユーザの作成に失敗しました: %w", err)
	}
	return nil
}

func (repo *UserRepository) GetByID(id uint) (ret0 *entity.User, err error) {
	user, err := gorm.G[entity.User](repo.db).Where("id = ?", id).Order("id ASC").First(repo.ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("指定ユーザの取得に失敗しました: %w", err)
	}
	return &user, nil
}

func (repo *UserRepository) GetByUUID(userUUID uuid.UUID) (ret0 *entity.User, err error) {
	user, err := gorm.G[entity.User](repo.db).Where("uuid = ?", userUUID.String()).
		Where("hidden = ?", false).Order("id ASC").First(repo.ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, fmt.Errorf("指定されたユーザUUIDは存在しませんでした: %w", err)
	}
	repo.AttachImageBase64(&user)
	return &user, nil
}

// GetDeleteUserByUUID は論理削除済みのユーザのみを UUID 指定で取得する。
func (repo *UserRepository) GetDeleteUserByUUID(userUUID uuid.UUID) (ret0 *entity.User, err error) {
	user, err := gorm.G[entity.User](repo.unscoped).
		Scopes(func(stmt *gorm.Statement) { stmt.Unscoped = true }).
		Where("uuid = ? AND deleted_at IS NOT NULL", userUUID.String()).
		Order("id ASC").First(repo.ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, fmt.Errorf("指定された削除済みユーザUUIDは存在しませんでした: %w", err)
	}
	return &user, nil
}

func (repo *UserRepository) GetByUUIDs(userUUIDs []string) (ret0 []entity.User, err error) {
	if len(userUUIDs) == 0 {
		return []entity.User{}, nil
	}
	users, err := gorm.G[entity.User](repo.db).Where("uuid IN ?", userUUIDs).
		Where("hidden = ?", false).Order("id ASC").Find(repo.ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, fmt.Errorf("指定されたユーザUUIDは存在しませんでした: %w", err)
	}
	return users, nil
}

func (repo *UserRepository) GetByIDs(ids []uint) (ret0 []entity.User, err error) {
	if len(ids) == 0 {
		return []entity.User{}, nil
	}
	users, err := gorm.G[entity.User](repo.db).Where("id IN ?", ids).
		Where("hidden = ?", false).Order("id ASC").Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("ユーザIDのバッチ取得に失敗しました: %w", err)
	}
	return users, nil
}

func (repo *UserRepository) GetActiveUsersByIDs(ids []uint) (ret0 []entity.User, err error) {
	if len(ids) == 0 {
		return []entity.User{}, nil
	}
	users, err := gorm.G[entity.User](repo.db).
		Where("id IN ?", ids).
		Not("suspended = ?", true).
		Where("hidden = ?", false).
		Order("id ASC").Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("ユーザIDのバッチ取得に失敗しました: %w", err)
	}
	return users, nil
}

func (repo *UserRepository) GetByDepartmentID(departmentID uint) (ret0 []entity.User, err error) {
	var memberUserIDs []uint
	if err = repo.db.WithContext(repo.ctx).
		Model(&entity.DepartmentMember{}).
		Where("department_id = ?", departmentID).
		Pluck("user_id", &memberUserIDs).Error; err != nil {
		return nil, fmt.Errorf("部署所属ユーザの取得に失敗しました: %w", err)
	}
	if len(memberUserIDs) == 0 {
		return []entity.User{}, nil
	}
	users, err := gorm.G[entity.User](repo.db).
		Where("id IN ?", memberUserIDs).
		Order("id ASC").
		Preload("DepartmentMembers", nil).
		Preload("DepartmentMembers.Department", nil).
		Preload("DepartmentMembers.Role", nil).
		Preload("TeamMembers", nil).
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("部署ID指定でのユーザ情報取得処理に失敗しました: %w", err)
	}
	return users, nil
}

func (repo *UserRepository) GetAll() (ret0 []entity.User, err error) {
	users, err := gorm.G[entity.User](repo.db).Order("id ASC").
		Where("hidden = ?", false).
		Preload("DepartmentMembers", nil).
		Preload("DepartmentMembers.Department", nil).
		Preload("DepartmentMembers.Role", nil).
		Preload("TeamMembers", nil).
		Preload("TeamMembers.Team", nil).
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("ユーザの全取得に失敗しました: %w", err)
	}
	return users, nil
}

func (repo *UserRepository) OnlyPeriodicallySyncGetLDAPUsers() ([]entity.User, error) {
	users, err := gorm.G[entity.User](repo.unscoped).
		Order("id ASC").
		Scopes(func(db *gorm.Statement) { db.Unscoped = true }).
		Select("id,name,email,suspended").
		Preload("DepartmentMembers", nil).
		Where("password IS NULL OR TRIM(password) = ''").
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("ユーザの全取得に失敗しました: %w", err)
	}
	return users, nil
}

func preloads(chainInterface gorm.ChainInterface[entity.User]) gorm.ChainInterface[entity.User] {
	return chainInterface.
		Preload("DepartmentMembers", nil).
		Preload("DepartmentMembers.Department", nil).
		Preload("DepartmentMembers.Role", nil).
		Preload("TeamMembers", nil).
		Preload("TeamMembers.Team", nil)
}

func likeContains(q string) string {
	q = strings.ToLower(strings.TrimSpace(q))
	q = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
	return "%" + q + "%"
}

func (repo *UserRepository) GetByFilter(textQ string, hasDepartmentFilter bool, departmentMemberUUIDs []string, suspended *bool, deletedOnly bool) (filteredUsers []entity.User, err error) {
	var query gorm.ChainInterface[entity.User]
	if hasDepartmentFilter && len(departmentMemberUUIDs) == 0 {
		return []entity.User{}, nil
	}
	if deletedOnly {
		query = gorm.G[entity.User](repo.unscoped).
			Scopes(func(stmt *gorm.Statement) { stmt.Unscoped = true }).
			Order("id ASC").
			Where("deleted_at IS NOT NULL")
	} else {
		query = preloads(gorm.G[entity.User](repo.db).Order("id ASC")).
			Where("hidden = ?", false)
	}
	if strings.TrimSpace(textQ) != "" {
		nameOrEmailQuery := likeContains(strings.ToLower(textQ))
		query = query.Where("(name LIKE ? ESCAPE '\\' OR email LIKE ? ESCAPE '\\')", nameOrEmailQuery, nameOrEmailQuery)
	}
	if len(departmentMemberUUIDs) > 0 {
		query = query.Where("uuid IN ?", departmentMemberUUIDs)
	}
	if suspended != nil {
		query = query.Where("suspended = ?", *suspended)
	}
	users, err := query.Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("フィルタ済みユーザ取得に失敗しました: %w", err)
	}
	return users, nil
}

func (repo *UserRepository) SetSuspendedByIDs(ids []uint, suspended bool) (err error) {
	if len(ids) == 0 {
		return nil
	}
	if _, err = gorm.G[entity.User](repo.db).Where("id IN ?", ids).
		Where("hidden = ?", false).Update(repo.ctx, "suspended", suspended); err != nil {
		return fmt.Errorf("ユーザの停止状態の更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *UserRepository) SetAuthorityByIDs(ids []uint, authority int) (err error) {
	if len(ids) == 0 {
		return nil
	}
	if _, err = gorm.G[entity.User](repo.db).Where("id IN ?", ids).
		Where("hidden = ?", false).Update(repo.ctx, "authority", authority); err != nil {
		return fmt.Errorf("ユーザの権限の更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *UserRepository) SetSystemRoleByIDs(ids []uint, systemRole int) (err error) {
	if len(ids) == 0 {
		return nil
	}
	if _, err = gorm.G[entity.User](repo.db).Where("id IN ?", ids).
		Where("hidden = ?", false).Update(repo.ctx, "system_role", systemRole); err != nil {
		return fmt.Errorf("ユーザのロールの更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *UserRepository) UpdateByID(user *entity.User) (err error) {
	const op = "users_pository.UpdateByID"
	if user == nil {
		logutils.Warn(repo.ctx, logutils.LayerRepository, op, "アップデート対象のデータが空データ（nil）です。")
		return nil
	}

	if _, err = gorm.G[entity.User](repo.db).Where("id = ?", user.ID).Omit(clause.Associations).Updates(repo.ctx, *user); err != nil {
		return fmt.Errorf("ユーザ情報の更新に失敗しました: %w", err)
	}
	return nil
}

func (repo *UserRepository) UpdateColumns(id uint, columns map[string]any) (err error) {
	if len(columns) == 0 {
		return nil
	}
	if err = repo.db.WithContext(repo.ctx).Model(&entity.User{}).Where("id = ?", id).Updates(columns).Error; err != nil {
		return fmt.Errorf("ユーザ情報の更新に失敗しました: %w", err)
	}
	return nil
}

// ClearDeletedUserImageURI は論理削除済みユーザの image_uri のみを NULL にする。
func (repo *UserRepository) ClearDeletedUserImageURI(id uint) (err error) {
	if id == 0 {
		return fmt.Errorf("対象のユーザが指定されていません")
	}
	if err = repo.unscoped.WithContext(repo.ctx).Unscoped().Model(&entity.User{}).
		Where("id = ? AND deleted_at IS NOT NULL", id).
		UpdateColumn("image_uri", nil).Error; err != nil {
		return fmt.Errorf("削除済みユーザのアイコンURIのクリアに失敗しました: %w", err)
	}
	return nil
}

func (repo *UserRepository) SoftDeleteByID(id uint) (err error) {
	if id == 0 {
		return fmt.Errorf("削除対象のユーザが指定されていません")
	}
	err = repo.db.WithContext(repo.ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := gorm.G[entity.DepartmentMember](tx).Where("user_id = ?", id).Delete(repo.ctx); err != nil {
			return fmt.Errorf("部署メンバー一覧からの削除に失敗しました: %w", err)
		}
		if _, err := gorm.G[entity.TeamMember](tx).Where("member_id = ?", id).Delete(repo.ctx); err != nil {
			return fmt.Errorf("チームメンバー一覧からの削除に失敗しました: %w", err)
		}
		if _, err := gorm.G[entity.Department](tx).Where("head_user_id = ?", id).Update(repo.ctx, "head_user_id", 0); err != nil {
			return fmt.Errorf("部長フラグのクリアに失敗しました: %w", err)
		}
		if _, err := gorm.G[entity.User](tx).Where("id = ?", id).
			Where("hidden = ?", false).Delete(repo.ctx); err != nil {
			return fmt.Errorf("ユーザの削除に失敗しました: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("ユーザの削除に失敗しました: %w", err)
	}
	return nil
}
