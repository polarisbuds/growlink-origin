package authenticate_usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"growlink/internal/application/converter"
	outputmodel "growlink/internal/application/model/output_model"
	"growlink/internal/domain/entity"
	redis_entity "growlink/internal/domain/entity/redis"
	ldap_interface "growlink/internal/domain/interface/external/ldap_interface"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"
	"growlink/internal/shared/auth"
	"growlink/internal/shared/config"
	"growlink/internal/shared/crypto"
	logutils "growlink/internal/shared/logUtils"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type AuthUsecase struct {
	ldapClient     ldap_interface.LDAPClient
	userRepo       repository_interface.UserRepository
	deptRepo       repository_interface.DepartmentRepository
	deptMemberRepo repository_interface.DepartmentMemberRepository
	redisRepo      repository_interface.RedisRepository
}

type LoginResult struct {
	Token string
	User  outputmodel.UserOutput
}

const opAuth = "auth_usecase"

func NewAuthUsecase(ldapClient ldap_interface.LDAPClient,
	userRepo repository_interface.UserRepository,
	deptRepo repository_interface.DepartmentRepository,
	deptMemberRepo repository_interface.DepartmentMemberRepository,
	redisRepo repository_interface.RedisRepository) *AuthUsecase {
	return &AuthUsecase{
		ldapClient:     ldapClient,
		userRepo:       userRepo,
		deptRepo:       deptRepo,
		deptMemberRepo: deptMemberRepo,
		redisRepo:      redisRepo,
	}
}

func (uc *AuthUsecase) LoginLDAP(ctx context.Context, email, password string) (loginResult LoginResult, err error) {
	const op = opAuth + ".LoginLDAP"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.String("email", email),
	)
	defer func() {
		done(err)
	}()
	if uc.ldapClient == nil {
		return LoginResult{}, fmt.Errorf("LDAP認証は設定されていません")
	}
	loginName := strings.TrimSuffix(email, "@cap-net.co.jp")

	ldapUser, err := uc.ldapClient.Authenticate(loginName, password)
	if err != nil {
		logutils.Error(ctx, logutils.LayerUsecase, op, "LDAP認証失敗", slog.String("email", email), slog.String("err", err.Error()))
		return LoginResult{}, fmt.Errorf("LDAP認証に失敗しました: %w", err)
	}

	if _, err = uc.ensureDepartmentFromLDAP(ctx, ldapUser.Department); err != nil {
		return LoginResult{}, err
	}

	user, err := uc.userRepo.GetByEmail(ldapUser.Mail)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return LoginResult{}, err
		}
		user = &entity.User{
			Name:      ldapUser.Name,
			Email:     ldapUser.Mail,
			Authority: valueobject.AuthorityGeneral,
		}
		if err = uc.userRepo.Create(user); err != nil {
			return LoginResult{}, err
		}
		deptID, err := uc.departmentIDForNewLDAPUser(ldapUser.Department)
		if err != nil {
			return LoginResult{}, err
		}
		roleID := defaultRoleID()
		members, err := uc.deptMemberRepo.GetByDepartmentID(deptID)
		if err != nil {
			return LoginResult{}, err
		}
		members = append(members, entity.DepartmentMember{
			DepartmentID: deptID,
			UserID:       user.ID,
			RoleID:       roleID,
		})
		if err = uc.deptMemberRepo.ReplaceByDepartment(deptID, members); err != nil {
			return LoginResult{}, err
		}
	} else {
		user.Name = ldapUser.Name
		if err = uc.userRepo.UpdateByID(user); err != nil {
			return LoginResult{}, err
		}
	}
	if user.DeletedAt.Valid {
		return LoginResult{}, fmt.Errorf("アカウントは削除されています")
	}
	if user.Suspended {
		return LoginResult{}, fmt.Errorf("アカウントは停止されています")
	}

	token, jti, err := issueToken(user)
	if err != nil {
		return LoginResult{}, err
	}
	logutils.Info(ctx, logutils.LayerUsecase, op, "ログイン成功",
		slog.String("method", "ldap"),
		slog.Uint64("user_id", uint64(user.ID)),
		slog.String("operator_uuid", user.UUID.String()),
	)
	if err := uc.setLoginSession(ctx, user.UUID.String(), jti); err != nil {
		return LoginResult{}, fmt.Errorf("セッション情報の書き込みに失敗しました: %w", err)
	}

	uc.writeIconCache(ctx, op, user)

	loginResult = LoginResult{
		Token: token,
		User:  converter.UserEntityToOutput(*user),
	}
	return loginResult, nil
}

func (uc *AuthUsecase) LoginBasic(ctx context.Context, email, password string) (loginResult LoginResult, err error) {
	const op = opAuth + ".LoginBasic"
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.String("email", email),
	)
	defer func() {
		done(err)
	}()
	user, err := uc.userRepo.GetByEmail(email)
	if err != nil {
		return LoginResult{}, fmt.Errorf("アカウントが存在しません")
	}
	if user.Password == nil {
		return LoginResult{}, fmt.Errorf("パスワードが入力されていません")
	}
	ok, err := crypto.VerifyPassword(password, config.GetPepper(), *user.Password)
	if err != nil || !ok {
		return LoginResult{}, fmt.Errorf("メールアドレスかパスワードが誤っています")
	}
	if user.Suspended {
		return LoginResult{}, fmt.Errorf("アカウントは停止されています")
	}
	token, jti, err := issueToken(user)
	if err != nil {
		return LoginResult{}, err
	}
	logutils.Info(ctx, logutils.LayerUsecase, op, "ログイン成功",
		slog.String("method", "basic"),
		slog.Uint64("user_id", uint64(user.ID)),
		slog.String("operator_uuid", user.UUID.String()),
	)
	if err := uc.setLoginSession(ctx, user.UUID.String(), jti); err != nil {
		return LoginResult{}, fmt.Errorf("セッション情報の書き込みに失敗しました: %w", err)
	}
	uc.writeIconCache(ctx, op, user)
	loginResult = LoginResult{
		Token: token,
		User:  converter.UserEntityToOutput(*user),
	}
	return loginResult, nil
}

func (uc *AuthUsecase) writeIconCache(ctx context.Context, op string, user *entity.User) {
	exists, err := uc.redisRepo.IsExists(ctx, user.UUID.String())
	var iconCache redis_entity.IconCache
	if err != nil {
		logutils.Info(ctx, logutils.LayerUsecase, op, "ユーザアイコンのキャッシュが見つかりませんでした", slog.String("method", "ldap"),
			slog.Uint64("user_id", uint64(user.ID)),
			slog.String("operator_uuid", user.UUID.String()))
	} else if exists {
		value, err := uc.redisRepo.Get(ctx, user.UUID.String())
		if err != nil {
			logutils.Warn(ctx, logutils.LayerUsecase, op, "アイコンデータのキャッシュ取得に失敗しました。新しいキャッシュを作成します。",
				slog.String("method", "ldap"),
				slog.Uint64("user_id", uint64(user.ID)),
				slog.String("operator_uuid", user.UUID.String()))
		}
		if err := json.Unmarshal(value, &iconCache); err != nil {
			logutils.Warn(ctx, logutils.LayerUsecase, op, "アイコンキャッシュのJSONアンマーシャルに失敗しました。新しいキャッシュを作成します。",
				slog.String("method", "ldap"),
				slog.Uint64("user_id", uint64(user.ID)),
				slog.String("operator_uuid", user.UUID.String()))
		}
	}
	var writeIconCache bool
	if !exists || err != nil || (user.ImageURI != nil && iconCache.ImageName != *user.ImageURI) {
		writeIconCache = true
		uc.userRepo.AttachImageBase64(user)
	}

	if writeIconCache {
		iconCache := redis_entity.IconCache{ImageName: *user.ImageURI, ImageBase64: *user.ImageBase64}
		if err := uc.redisRepo.Set(ctx, fmt.Sprintf("img:%s", user.UUID.String()), iconCache, &redis.SetArgs{
			KeepTTL: false,
			TTL:     1 * time.Hour,
		}); err != nil {
			logutils.Warn(ctx, logutils.LayerUsecase, op, "Base64エンコード済みのアイコンをCacheに保存できませんでした",
				slog.String("method", "ldap"),
				slog.Uint64("user_id", uint64(user.ID)),
				slog.String("operator_uuid", user.UUID.String()))
		}
	}
}

func (uc *AuthUsecase) setLoginSession(ctx context.Context, uuid, jti string) error {
	session := redis_entity.UserSession{
		JTI:       jti,
		LoginedAt: time.Now(),
	}

	if err := uc.redisRepo.Set(ctx, uuid, session, &redis.SetArgs{
		TTL:     1 * time.Hour,
		KeepTTL: false,
	}); err != nil {
		logutils.Error(ctx, logutils.LayerUsecase, opAuth+".setLoginSession", "セッションの作成に失敗しました", "uuid", uuid, "jti", jti, "err", err.Error())
		return err
	}
	return nil
}

func issueToken(user *entity.User) (token string, jti string, err error) {
	jti = uuid.NewString()
	claims := auth.CustomClaims{
		ID:         jti,
		UserID:     user.ID,
		UUID:       user.UUID.String(),
		Email:      user.Email,
		Name:       user.Name,
		Authority:  user.Authority,
		SystemRole: user.SystemRole,
		ExpiresAt:  jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
		IssuedAt:   jwt.NewNumericDate(time.Now()),
	}
	token, err = jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(config.GetJWTKey()))
	return token, jti, err
}

func defaultRoleID() uint {
	if v := os.Getenv("LDAP_DEFAULT_ROLE_ID"); v != "" {
		var id uint
		if _, err := fmt.Sscan(v, &id); err == nil && id > 0 {
			return id
		}
	}
	return 1
}

func defaultDepartmentID() uint {
	if v := os.Getenv("LDAP_DEFAULT_DEPARTMENT_ID"); v != "" {
		var id uint
		if _, err := fmt.Sscan(v, &id); err == nil && id > 0 {
			return id
		}
	}
	return 1
}

func (uc *AuthUsecase) departmentIDForNewLDAPUser(ldapDepartment string) (uint, error) {
	name := strings.TrimSpace(ldapDepartment)
	if name == "" {
		return defaultDepartmentID(), nil
	}
	dept, err := uc.deptRepo.GetByName(name)
	if err != nil {
		return 0, err
	}
	if dept == nil {
		return 0, nil
	}

	return dept.ID, nil
}

func (uc *AuthUsecase) ensureDepartmentFromLDAP(ctx context.Context, ldapDepartment string) (uint, error) {
	const op = opAuth + ".ensureDepartmentFromLDAP"
	name := strings.TrimSpace(ldapDepartment)
	if name == "" {
		return 0, nil
	}
	dept, err := uc.deptRepo.GetByName(name)
	if err != nil {
		return 0, err
	}
	if dept != nil {
		return dept.ID, nil
	}
	newDept := &entity.Department{Name: name}
	if err := uc.deptRepo.Create(newDept); err != nil {
		logutils.Error(ctx, logutils.LayerUsecase, op, "LDAP部署の作成失敗", slog.String("department", name), slog.String("err", err.Error()))
		return 0, err
	}
	logutils.Info(ctx, logutils.LayerUsecase, op, "LDAP部署を追加",
		slog.String("department", name),
		slog.Uint64("department_id", uint64(newDept.ID)),
		slog.String("department_uuid", newDept.UUID.String()),
	)
	return newDept.ID, nil
}
