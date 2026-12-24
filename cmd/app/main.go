package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"sync"
	"time"

	"growlink/internal/adapter/handler"
	"growlink/internal/application/usecase/authenticate_usecase"
	"growlink/internal/application/usecase/healthcheck_usecase"
	"growlink/internal/application/usecase/lineworks_usecase"
	"growlink/internal/application/usecase/log_usecase"
	"growlink/internal/application/usecase/management_usecase"
	"growlink/internal/application/usecase/management_usecase/line_works_messages_usecase"
	meeting_mng_usecase "growlink/internal/application/usecase/management_usecase/meeting_management_usecase"
	"growlink/internal/application/usecase/management_usecase/org_admin_usecase"
	pairing_mng_usecase "growlink/internal/application/usecase/management_usecase/pairing_management_usecase"
	periodic_meeting_ignore_usecase "growlink/internal/application/usecase/management_usecase/periodic_meeting_ignore_usecase"
	progress_mng_usecase "growlink/internal/application/usecase/management_usecase/progress_management_usecase"
	"growlink/internal/application/usecase/management_usecase/remind_settings_usecase"
	"growlink/internal/application/usecase/management_usecase/role_admin_usecase"
	template_mng_usecase "growlink/internal/application/usecase/management_usecase/template_management_usecase"
	"growlink/internal/application/usecase/management_usecase/user_admin_usecase"
	"growlink/internal/application/usecase/meeting_usecase"
	"growlink/internal/application/usecase/pairing_usecase"
	"growlink/internal/application/usecase/planning_usecase"
	"growlink/internal/application/usecase/redis_usecase"
	"growlink/internal/application/usecase/setting_usecase"
	"growlink/internal/infrastructure/external/ldap"
	"growlink/internal/infrastructure/external/lineworks"
	applogger "growlink/internal/infrastructure/logger"
	infrastructure "growlink/internal/infrastructure/postgresql"
	"growlink/internal/infrastructure/redis"
	"growlink/internal/infrastructure/repository"
	"growlink/internal/infrastructure/repository/cache"
	"growlink/internal/shared/config"
	"growlink/internal/shared/utils"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(".env"); err != nil && !os.IsNotExist(err) {
		panic(err)
	}
	loc, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		panic(err)
	}
	time.Local = loc
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if err := runHealthcheck(); err != nil {
			os.Exit(1)
		}
		return
	}

	level := slog.LevelInfo
	if config.IsDevelop() {
		level = slog.LevelDebug
	}
	logs, err := applogger.New(applogger.Options{
		Dir:          config.GetLogDir(),
		Level:        level,
		AccessStdout: true,
	})
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := logs.Close(); err != nil {
			slog.Error("failed to close log files", "err", err)
		}
	}()
	slog.SetDefault(logs.App)

	logRepo, err := repository.NewLogRepository(config.GetLogDir())
	if err != nil {
		slog.Error("failed to open log directory", "err", err)
		os.Exit(1)
	}
	defer func() {
		if err := logRepo.Close(); err != nil {
			slog.Error("failed to close log directory", "err", err)
		}
	}()

	maxProc := runtime.GOMAXPROCS(runtime.NumCPU() / 2)
	slog.Info("Use processor limit", "maxProc", maxProc)

	if err := os.MkdirAll(config.GetUploadDir(), 0755); err != nil {
		slog.Error("failed to create uploads dir", "err", err)
		os.Exit(1)
	}

	ec := handler.NewEcho(logs.Access, logs.Panic)

	db, err := infrastructure.NewPostgresqlDB(config.GetPostgresqlDSN())
	if err != nil {
		slog.Error("failed to connect to postgresql", "err", err)
		os.Exit(1)
	}

	ctx := context.Background()
	userRepo := repository.NewUserRepository(ctx, db, config.GetUploadDir())
	meetingRepo := repository.NewMeetingRepository(ctx, db)
	pairingRepo := repository.NewPairingRepository(ctx, db)
	answerRepo := repository.NewAnswerRepository(ctx, db)
	templateRepo := repository.NewTemplateRepository(ctx, db)
	topicRepo := repository.NewTopicRepository(ctx, db)
	teamMemberRepo := repository.NewTeamMemberRepository(ctx, db)
	answerCommentRepo := repository.NewAnswerCommentRepository(ctx, db)
	meetingCommentRepo := repository.NewMeetingCommentRepository(ctx, db)
	uploadRepo := repository.NewStorageRepository(ctx, config.GetUploadDir())
	deptRepo := repository.NewDepartementRepository(ctx, db)
	teamRepo := repository.NewTeamsRepository(ctx, db)
	deptHierarchyRepo := repository.NewDepartmentHierarchyRepository(ctx, db)
	deptMemberRepo := repository.NewDepartmentMemberRepository(ctx, db)
	roleRepo := repository.NewRoleRepository(ctx, db)
	systemSettingsRepo := repository.NewSystemSettingsRepository(ctx, db)
	lineWorksMessageSettingRepo := repository.NewLineWorksMessageSettingRepository(ctx, db)
	periodicMeetingIgnoreRepo := repository.NewPeriodicaryCreateMeetingIgnoreSettingRepository(ctx, db)
	healthcheckRepo, err := repository.NewHealthcheckRepository(ctx, db)
	if err != nil {
		slog.Error("Healthcheck用のリポジトリが起動できませんでした", "err", err.Error())
		os.Exit(3)
	}
	redisCli, err := redis.NewRedisClient()
	if err != nil {
		slog.Error("Redisクライアントの作成に失敗しました", "err", err)
		os.Exit(1)
	}
	defer redisCli.Close()
	sessionRepo := repository.NewSessionRepository(redisCli)
	masterCache := cache.NewMasterCache(cache.NewStore(ctx, sessionRepo))
	userRepoCached := cache.NewCachedUserRepository(userRepo, masterCache, false)
	templateRepoCached := cache.NewCachedTemplateRepository(templateRepo, masterCache)
	topicRepoCached := cache.NewCachedTopicRepository(topicRepo, masterCache)
	teamMemberRepoCached := cache.NewCachedTeamMemberRepository(teamMemberRepo, masterCache, false)
	deptRepoCached := cache.NewCachedDepartmentRepository(deptRepo, masterCache, false)
	teamRepoCached := cache.NewCachedTeamRepository(teamRepo, masterCache, false)
	deptHierarchyRepoCached := cache.NewCachedDepartmentHierarchyRepository(deptHierarchyRepo, masterCache, false)
	deptMemberRepoCached := cache.NewCachedDepartmentMemberRepository(deptMemberRepo, masterCache, false)
	roleRepoCached := cache.NewCachedRoleRepository(roleRepo, masterCache, false)
	systemSettingsRepoCached := cache.NewCachedSystemSettingsRepository(systemSettingsRepo, masterCache)
	lineWorksMessageSettingRepoCached := cache.NewCachedLineWorksMessageSettingRepository(lineWorksMessageSettingRepo, masterCache)
	tableTokenUC := redis_usecase.NewTableTokenUsecase(sessionRepo)
	tableTokenUC.SetEnsure(masterCache.Ensure)
	tableTokenUC.SetCombinedHash(masterCache.CombinedHash)

	ldapSetting, err := ldap.NewLDAPSetting()
	var ldapClient *ldap.LDAPClient
	if err != nil {
		slog.Warn("LDAP not configured", "err", err)
	} else {
		ldapClient = ldap.NewClient(ldapSetting)
	}

	setting, ok, err := lineworks.Load()
	if err != nil {
		slog.Error("Line WorksのAPIの設定の読込に失敗しました: %w", slog.String("err", err.Error()))
		os.Exit(2)
	}
	if !ok {
		slog.Error("Line WorksのAPIの設定取得に失敗しました")
		os.Exit(2)
	}
	client, err := lineworks.NewClient(setting)
	if err != nil {
		slog.Error("Line Worksのクライアント作成に失敗しました: %w", slog.String("err", err.Error()))
		os.Exit(2)
	}

	authUC := authenticate_usecase.NewAuthUsecase(ldapClient, userRepoCached, deptRepoCached, deptMemberRepoCached, sessionRepo)
	answerCommenter := meeting_usecase.NewAnswerCommenterUsecase(answerCommentRepo)
	meetingBundle := meeting_usecase.Bundle{
		List:                   meeting_usecase.NewMeetingListUsecase(meetingRepo, pairingRepo),
		AnswerReader:           meeting_usecase.NewAnswerReaderUsecase(answerRepo),
		DraftSaver:             meeting_usecase.NewDraftSaverUsecase(meetingRepo, answerRepo),
		Submitter:              meeting_usecase.NewSubmitterUsecase(meetingRepo, answerRepo),
		SubmitCanceller:        meeting_usecase.NewSubmitCancellerUsecase(meetingRepo),
		AnswerCommenter:        answerCommenter,
		MentorMeetingCompleter: meeting_usecase.NewMentorMeetingCompleterUsecase(meetingRepo, answerRepo, answerCommenter),
		MeetingCommenter:       meeting_usecase.NewMeetingCommenterUsecase(meetingCommentRepo),
	}
	meetingBundle.API = meeting_usecase.NewMeetingAPIUsecase(
		meetingRepo,
		userRepoCached,
		answerRepo,
		meetingBundle.AnswerReader,
		meetingBundle.DraftSaver,
		meetingBundle.Submitter,
		meetingBundle.SubmitCanceller,
		meetingBundle.MentorMeetingCompleter,
		meetingBundle.MeetingCommenter,
		meetingBundle.AnswerCommenter,
	)

	gormTransactor := infrastructure.NewGormTransactor(ctx, db, config.GetUploadDir()).WithCache(masterCache)
	systemSettingUC := remind_settings_usecase.NewRemindSettings(systemSettingsRepoCached, make(chan any, 1))
	managementBundle := management_usecase.Bundle{
		Meeting:         meeting_mng_usecase.NewMeetingViewer(meetingRepo, pairingRepo, userRepoCached, teamMemberRepoCached),
		MeetingCreator:  meeting_mng_usecase.NewMeetingCreator(meetingRepo, pairingRepo, userRepoCached, templateRepoCached),
		MeetingUpdater:  meeting_mng_usecase.NewMeetingUpdater(meetingRepo, userRepoCached),
		MeetingDeleter:  meeting_mng_usecase.NewMeetingDeleter(meetingRepo),
		Pairing:         pairing_mng_usecase.NewPairingViewer(userRepoCached, pairingRepo, teamMemberRepoCached, teamRepoCached, deptRepoCached),
		PairingCreator:  pairing_mng_usecase.NewPairingCreator(pairingRepo, userRepoCached),
		PairingUpdater:  pairing_mng_usecase.NewPairingUpdater(pairingRepo),
		PairingDeleter:  pairing_mng_usecase.NewPairingDeleter(pairingRepo),
		Template:        template_mng_usecase.NewTemplateViewer(templateRepoCached),
		TemplateCreator: template_mng_usecase.NewTemplateCreator(templateRepoCached, topicRepoCached),
		TemplateUpdater: template_mng_usecase.NewTemplateUpdater(templateRepoCached, topicRepoCached),
		TemplateDeleter: template_mng_usecase.NewTemplateDeleter(templateRepoCached, topicRepoCached),
		TemplateCopier:  template_mng_usecase.NewTemplateCopier(templateRepoCached, topicRepoCached),
		UserAdmin: user_admin_usecase.NewUserAdmin(
			userRepoCached,
			deptMemberRepoCached,
			teamMemberRepoCached,
			deptRepoCached,
			teamRepoCached,
			roleRepoCached,
			gormTransactor,
		),
		OrgAdmin: org_admin_usecase.NewOrgAdmin(
			deptRepoCached, teamRepoCached, deptHierarchyRepoCached, deptMemberRepoCached, teamMemberRepoCached, userRepoCached,
			gormTransactor,
		),
		RemindSettings:    systemSettingUC,
		LineWorksMessages: line_works_messages_usecase.NewLineWorksMessages(lineWorksMessageSettingRepoCached),
		RoleAdmin:         role_admin_usecase.NewRoleAdmin(roleRepoCached),
		PeriodicMeetingIgnore: periodic_meeting_ignore_usecase.NewPeriodicMeetingIgnore(
			periodicMeetingIgnoreRepo,
			userRepoCached,
		),
	}

	planningAccess := planning_usecase.NewPlanningAccessUsecase(
		meetingRepo,
		userRepoCached,
		deptRepoCached,
		deptMemberRepoCached,
		deptHierarchyRepoCached,
		teamRepoCached,
		teamMemberRepoCached,
		managementBundle.Meeting,
		meetingBundle.List,
		managementBundle.Pairing,
		managementBundle.PairingUpdater,
		pairingRepo,
	)
	meetingBundle.API.SetPlanningAccess(planningAccess)

	managementBundle.Progress = progress_mng_usecase.NewProgressViewer(
		meetingRepo,
		planningAccess,
		pairingRepo,
		deptRepoCached,
		deptHierarchyRepoCached,
		deptMemberRepoCached,
		teamRepoCached,
		teamMemberRepoCached,
	)

	healthcheckUC := healthcheck_usecase.NewHealthcheckUsecase(healthcheckRepo, sessionRepo)

	pairingListCreatorUC := pairing_usecase.NewPairingListCreatorUsecase(pairingRepo, userRepoCached)
	deps := handler.Deps{
		Healthcheck: healthcheckUC,
		Auth:        authUC,
		Meeting:     meetingBundle,
		Management:  managementBundle,
		Pairing:     pairingListCreatorUC,
		PairingBrk:  pairing_usecase.NewPairingBreakerUsecase(pairingRepo, userRepoCached),
		Setting:     setting_usecase.NewIconRegisterUsecase(uploadRepo, userRepoCached),
		SettingRm:   setting_usecase.NewIconRemoverUsecase(uploadRepo, userRepoCached),
		Profile:     setting_usecase.NewProfileUsecase(userRepoCached, sessionRepo),
		Planning:    planningAccess,
		LineWorks:   lineworks_usecase.New(client, lineWorksMessageSettingRepoCached, meetingRepo, pairingRepo),
		Log:         log_usecase.NewLogUsecase(logRepo),
		UserSession: redis_usecase.NewUserSessionUsecase(sessionRepo),
		TableCache:  tableTokenUC,
	}

	handler.RegisterRoutes(ec, deps, logs.Audit)

	if ldapClient != nil {
		go runLDAPDirectorySync(authUC)
	}
	go runPeriodicReminder(systemSettingUC, deps.LineWorks)
	go runPeriodicMeetingCreator(managementBundle.MeetingCreator, managementBundle.Pairing, managementBundle.Template, deps.LineWorks, managementBundle.PeriodicMeetingIgnore)

	if err := ec.Start(":" + config.GetEchoPort()); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func runLDAPDirectorySync(uc *authenticate_usecase.AuthUsecase) {
	var mu sync.Mutex
	run := func() {
		mu.Lock()
		defer mu.Unlock()
		if err := uc.SyncDirectory(context.Background()); err != nil {
			slog.Error("ldap directory sync failed", "err", err)
		}
	}
	run()
	for {
		time.Sleep(time.Until(authenticate_usecase.NextDirectorySyncAt(time.Now())))
		run()
	}
}

func runPeriodicReminder(remindSettingUC *remind_settings_usecase.RemindSettings, notifyUC *lineworks_usecase.LineWorksUsecase) {
	var mu sync.Mutex
	run := func() {
		mu.Lock()
		defer mu.Unlock()

		ctx := context.Background()
		remindSetting, err := remindSettingUC.Get()
		if err != nil {
			slog.Error("remind settings load failed", "err", err)
			return
		}
		now := time.Now()
		if utils.IsRestDay(now) {
			slog.Debug("remind skipped: rest day")
			return
		}
		notifyEnabledMap := map[time.Weekday]bool{
			time.Monday:    remindSetting.NotifyAtMonday,
			time.Tuesday:   remindSetting.NotifyAtTuesday,
			time.Wednesday: remindSetting.NotifyAtWednesday,
			time.Thursday:  remindSetting.NotifyAtThursday,
			time.Friday:    remindSetting.NotifyAtFriday,
		}
		if !utils.MatchesRemind(now, remindSetting.NotifyStartWeek, notifyEnabledMap) {
			slog.Debug("remind skipped: cycle does not match today",
				"notifyStartWeek", remindSetting.NotifyStartWeek,
				"notifyEnableWeekdays", notifyEnabledMap,
			)
			return
		}
		if err := notifyUC.SendOverdueMeetingReminders(ctx); err != nil {
			slog.Error("remind send failed", "err", err)
		}
	}
	for {
		notifyTime := "10:00"
		if setting, err := remindSettingUC.Get(); err == nil && setting.NotifyTime != "" {
			notifyTime = setting.NotifyTime
		} else if err != nil {
			slog.Error("remind settings load failed before schedule", "err", err)
		}
		timer := time.NewTimer(time.Until(utils.NextRemindNotifyAt(time.Now(), notifyTime)))
		select {
		case <-timer.C:
			run()
		case <-remindSettingUC.Changed():
			slog.Info("設定が変更されました", slog.Any("now", time.Now()))
			timer.Stop()
		}
	}
}

func runPeriodicMeetingCreator(meetingCreator *meeting_mng_usecase.MeetingCreator, pairingViewer *pairing_mng_usecase.PairingViewer, templateViwer *template_mng_usecase.TemplateViewer, notifyUC *lineworks_usecase.LineWorksUsecase, ignoreSettingUC *periodic_meeting_ignore_usecase.PeriodicMeetingIgnore) {
	var mux sync.Mutex
	run := func() (err error) {
		mux.Lock()
		defer mux.Unlock()
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("毎月の自動面談作成に失敗しました: %v", r)
			}
		}()

		now := time.Now()
		ignoreList, err := ignoreSettingUC.List()
		if err != nil {
			slog.Error("list ignores failed", "err", err)
			return fmt.Errorf("面談作成日除外一覧の取得に失敗しました: %w", err)
		}
		for _, ignore := range ignoreList {
			if !now.Before(ignore.IgnoredAtFrom) && !now.After(ignore.IgnoredAtTo) {
				slog.Info("periodic meeting creation skipped by ignore setting",
					slog.Time("from", ignore.IgnoredAtFrom),
					slog.Time("to", ignore.IgnoredAtTo))
				return nil
			}
		}

		template, err := templateViwer.GetDefaultTemplate()
		if err != nil {
			slog.Error("get default template failed", slog.String("err", err.Error()))
			return fmt.Errorf("面談作成に利用するデフォルトのテンプレートが見つかりませんでした: %w", err)
		}
		pairings, err := pairingViewer.ListParingsByRemindTargets()
		if err != nil {
			slog.Error("list pairings failed", "err", err)
			return fmt.Errorf("ペアリング一覧が取得できませんでした: %w", err)
		}
		pairingIDs := make([]uint, len(pairings))
		for idx, pairing := range pairings {
			pairingIDs[idx] = pairing.ID
		}

		implementeDate := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
		meetings, err := meetingCreator.CreateMeetingByAll(template.ID, implementeDate, 1, nil, pairingIDs)
		if err != nil {
			slog.Error("failed periodically meeting create", "err", err, slog.Any("pairing_ids", pairingIDs), slog.Uint64("template_id", uint64(template.ID)))
			return fmt.Errorf("ペアの面談全作成（月次）に失敗しました: %w", err)
		}
		meetingUUIDs := make([]uuid.UUID, len(meetings))
		var cnt int
		for _, meeting := range meetings {
			id, err := uuid.Parse(meeting.UUID)
			if err != nil {
				slog.Error("cannot parse uuid", "err", err, slog.String("meeting_uuid", meeting.UUID))
				continue
			}
			meetingUUIDs[cnt] = id
			cnt++
		}
		meetingUUIDs = meetingUUIDs[:cnt]

		if err := notifyUC.SendCreateMeetingMsgsBySystem(context.Background(), meetingUUIDs); err != nil {
			slog.Error("failed create meeting", "err", err, slog.Any("meeting_uuids", meetingUUIDs))
			return fmt.Errorf("面談作成のLINE通知に失敗しました: %w", err)
		}
		return nil
	}

	for {
		time.Sleep(time.Until(utils.NextMonthFirstAt(time.Now(), 10, 0)))
		if err := run(); err != nil {
			slog.Error("月次面談自動作成に失敗しました", slog.String("error", err.Error()))
		}
	}
}
