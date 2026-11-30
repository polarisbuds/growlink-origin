package handler

import (
	"log/slog"

	"growlink/internal/adapter/handler/api"
	"growlink/internal/adapter/handler/page"
	authenticate_usecase "growlink/internal/application/usecase/authenticate_usecase"
	"growlink/internal/application/usecase/lineworks_usecase"
	"growlink/internal/application/usecase/log_usecase"
	management_usecase "growlink/internal/application/usecase/management_usecase"
	"growlink/internal/application/usecase/meeting_usecase"
	"growlink/internal/application/usecase/pairing_usecase"
	"growlink/internal/application/usecase/planning_usecase"
	"growlink/internal/application/usecase/setting_usecase"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/shared/config"

	"github.com/labstack/echo/v5"
)

type Deps struct {
	Auth           *authenticate_usecase.AuthUsecase
	Meeting        meeting_usecase.Bundle
	Management     management_usecase.Bundle
	Pairing        *pairing_usecase.PairingListCreatorUsecase
	PairingBrk     *pairing_usecase.PairingBreakerUsecase
	Setting        *setting_usecase.IconRegisterUsecase
	SettingRm      *setting_usecase.IconRemoverUsecase
	Profile        *setting_usecase.ProfileUsecase
	MeetingRepo    repository_interface.MeetingRepository
	AnswerRepo     repository_interface.AnswerRepository
	PairingRepo    repository_interface.PairingRepository
	TemplateRepo   repository_interface.TemplateRepository
	UserRepo       repository_interface.UserRepository
	TeamRepo       repository_interface.TeamRepository
	TeamMemberRepo repository_interface.TeamMemberRepository
	DepartmentRepo repository_interface.DepartmentRepository
	RoleRepo       repository_interface.RoleRepository
	Planning       *planning_usecase.PlanningAccessUsecase
	LineWorks      *lineworks_usecase.LineWorksUsecase
	Log            *log_usecase.LogUsecase
}

func RegisterRoutes(e *echo.Echo, deps Deps, auditLogger *slog.Logger) {
	e.File("/favicon.ico", "favicon.ico")
	e.Static("/static", "static")
	e.Static("/_app", "static/app/_app")
	e.Static("/uploads", config.GetUploadDir(), JWTConfig(auditLogger), ActiveUserCheck(deps.UserRepo, auditLogger))

	ph := page.New(page.Deps{
		Meeting:     deps.Meeting,
		Management:  deps.Management,
		Auth:        deps.Auth,
		UserRepo:    deps.UserRepo,
		MeetingRepo: deps.MeetingRepo,
	})
	ah := api.New(api.Deps{
		Auth:       deps.Auth,
		Meeting:    deps.Meeting,
		Management: deps.Management,
		Pairing:    deps.Pairing,
		PairingBrk: deps.PairingBrk,
		Setting:    deps.Setting,
		SettingRm:  deps.SettingRm,
		Profile:    deps.Profile,
		Planning:   deps.Planning,
		Lineworks:  deps.LineWorks,
		Log:        deps.Log,
	})

	e.GET("/login", ph.LoginPage)
	e.POST("/api/v1/login", ah.Login, auditLogging(auditLogger, true))

	spa := page.ServeSPA
	auth := e.Group("", JWTConfig(auditLogger), ActiveUserCheck(deps.UserRepo, auditLogger))
	auth.GET("/", spa, auditLogging(auditLogger, false))
	auth.GET("/meeting", spa, auditLogging(auditLogger, false))
	auth.GET("/meeting/new", spa, auditLogging(auditLogger, false))
	auth.GET("/meeting/:uuid", spa, auditLogging(auditLogger, false))

	auth.GET("/planning/meetings", spa, auditLogging(auditLogger, false))
	auth.GET("/planning/meetings/new", spa, auditLogging(auditLogger, false))
	pairPage := PlanningPairManagementPage(deps.Planning)
	auth.GET("/planning/pairs", spa, pairPage, auditLogging(auditLogger, false))
	auth.GET("/planning/pairs/new", spa, pairPage, auditLogging(auditLogger, false))
	auth.GET("/planning/templates", spa, auditLogging(auditLogger, false))
	auth.GET("/planning/templates/new", spa, auditLogging(auditLogger, false))
	auth.GET("/planning/templates/:uuid", spa, auditLogging(auditLogger, false))

	auth.GET("/meeting/all", redirectPage("/planning/meetings"), auditLogging(auditLogger, false))
	auth.GET("/pairing", redirectPage("/planning/pairs"), auditLogging(auditLogger, false))
	auth.GET("/pairing/new", redirectPage("/planning/pairs/new"), auditLogging(auditLogger, false))
	auth.GET("/pairing/:uuid/edit", redirectPage("/planning/pairs"), auditLogging(auditLogger, false))
	auth.GET("/template", redirectPage("/planning/templates"), auditLogging(auditLogger, false))
	auth.GET("/template/new", redirectPage("/planning/templates/new"), auditLogging(auditLogger, false))
	auth.GET("/template/:uuid", redirectPage("/planning/templates"), auditLogging(auditLogger, false))

	auth.GET("/setting", spa, auditLogging(auditLogger, false))
	auth.GET("/management", spa, SystemAdminPage(), auditLogging(auditLogger, false))
	auth.GET("/logs", spa, SystemAdminPage(), auditLogging(auditLogger, false))
	auth.GET("/progress", spa, ProgressPage(), auditLogging(auditLogger, false))
	auth.GET("/logout", ph.LogoutPage, auditLogging(auditLogger, true))

	apiAuth := e.Group("/api/v1", APIJWTConfig(auditLogger), ActiveUserCheckAPI(deps.UserRepo, auditLogger))
	apiAuth.POST("/logout", ah.Logout, auditLogging(auditLogger, true))
	apiAuth.GET("/avatar/me", ah.AvatarMe, auditLogging(auditLogger, false))
	apiAuth.GET("/avatar/:uuid", ah.AvatarByUUID, auditLogging(auditLogger, false))
	apiAuth.GET("/meetings/involved", ah.ListInvolvedMeetings, auditLogging(auditLogger, false))
	apiAuth.GET("/meetings/shared", ah.ListSharedMeetings, auditLogging(auditLogger, false))
	apiAuth.GET("/meetings/:uuid", ah.GetMeeting, auditLogging(auditLogger, false))
	apiAuth.PUT("/meetings/:uuid/sharers", ah.UpdateMeetingSharers, auditLogging(auditLogger, false))
	apiAuth.PUT("/meetings/:uuid/implemented-at", ah.UpdateMeetingImplementedAt, auditLogging(auditLogger, false))
	apiAuth.GET("/meetings/:uuid/sharer-candidates", ah.ListMeetingSharerCandidates, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings/:uuid/draft", ah.SaveDraft, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings/:uuid/submit", ah.SubmitMeeting, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings/:uuid/complete", ah.CompleteMentorMeeting, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings/:uuid/draft/cancel", ah.CancelSubmit, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings/:uuid/meeting-comment", ah.PostMeetingComment, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings/answer-comment", ah.PostAnswerComment, auditLogging(auditLogger, false))
	apiAuth.GET("/meetings/all", ah.ListMeetingsAll, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings/bulk/template", ah.BulkMeetingsChangeTemplate, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings/bulk/sharers", ah.BulkMeetingsReplaceSharers, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings/bulk/implemented-at", ah.BulkMeetingsChangeImplementedAt, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings/bulk/delete", ah.BulkMeetingsDelete, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings", ah.CreateMeeting, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings/all", ah.CreateMeetingByAll, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings/month", ah.CreateMeetingMonthly, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings/monthly", ah.CreateMeetingMonthly, auditLogging(auditLogger, false))
	apiAuth.POST("/meetings/monthly/pairings", ah.CreateMeetingMonthlyByPairings, auditLogging(auditLogger, false))

	pairAPI := PlanningPairManagementAPI(deps.Planning)
	apiAuth.GET("/pairings/meeting", ah.ListPairingsForMeeting, auditLogging(auditLogger, false))
	apiAuth.GET("/pairings", ah.ListPairings, pairAPI, auditLogging(auditLogger, false))
	apiAuth.GET("/pairings/:uuid", ah.GetPairing, pairAPI, auditLogging(auditLogger, false))
	apiAuth.GET("/pairings/:uuid/sharers", ah.ListPairingSharers, pairAPI, auditLogging(auditLogger, false))
	apiAuth.PUT("/pairings/:uuid/sharers", ah.UpdatePairingSharers, pairAPI, auditLogging(auditLogger, false))
	apiAuth.POST("/pairings", ah.CreatePairing, pairAPI, auditLogging(auditLogger, false))
	apiAuth.DELETE("/pairings/:uuid", ah.DeletePairing, pairAPI, auditLogging(auditLogger, false))

	apiAuth.GET("/templates", ah.ListTemplates, auditLogging(auditLogger, false))
	apiAuth.GET("/templates/:uuid", ah.GetTemplate, auditLogging(auditLogger, false))
	apiAuth.POST("/templates", ah.CreateTemplate, auditLogging(auditLogger, false))
	apiAuth.PUT("/templates/:uuid", ah.UpdateTemplate, auditLogging(auditLogger, false))
	apiAuth.PUT("/templates/:uuid/lock", ah.UpdateTemplateLock, auditLogging(auditLogger, false))
	apiAuth.PUT("/templates/:uuid/default", ah.UpdateTemplateDefault, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.DELETE("/templates/:uuid", ah.DeleteTemplate, auditLogging(auditLogger, false))
	apiAuth.POST("/templates/:uuid/copy", ah.CopyTemplate, auditLogging(auditLogger, false))

	apiAuth.GET("/planning/directory", ah.ListPlanningDirectory, auditLogging(auditLogger, false))

	apiAuth.GET("/progress/summary", ah.ProgressSummary, ProgressAPI(), auditLogging(auditLogger, false))
	apiAuth.GET("/progress/breakdown", ah.ProgressBreakdown, ProgressAPI(), auditLogging(auditLogger, false))
	apiAuth.GET("/progress/departments", ah.ProgressDepartments, ProgressAPI(), auditLogging(auditLogger, false))
	apiAuth.GET("/progress/detail/:uuid", ah.ProgressDetail, ProgressAPI(), auditLogging(auditLogger, false))
	apiAuth.GET("/progress/done-trend", ah.ProgressDoneTrend, ProgressAPI(), auditLogging(auditLogger, false))

	apiAuth.GET("/logs/dates", ah.ListLogDates, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.POST("/logs/download", ah.IssueLogDownload, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.GET("/logs/download/:key", ah.StreamLogDownload, SystemAdminAPI(), auditLogging(auditLogger, false))

	apiAuth.GET("/setting/profile", ah.GetProfile, auditLogging(auditLogger, false))
	apiAuth.PUT("/setting", ah.UpdateSetting, auditLogging(auditLogger, false))
	apiAuth.POST("/setting/icon", ah.UploadIcon, auditLogging(auditLogger, false))
	apiAuth.DELETE("/setting/icon", ah.DeleteIcon, auditLogging(auditLogger, false))

	apiAuth.GET("/management/users", ah.ListManagementUsers, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.POST("/management/users", ah.CreateManagementUser, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.PUT("/management/users/:uuid", ah.UpdateManagementUser, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.POST("/management/users/suspend", ah.SuspendManagementUsers, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.POST("/management/users/authority", ah.SetManagementUsersAuthority, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.POST("/management/users/system-role", ah.SetManagementUsersSystemRole, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.DELETE("/management/users/:uuid/icon", ah.DeleteManagementUserIcon, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.GET("/management/org/tree", ah.ListOrgTree, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.POST("/management/org/order", ah.MoveOrgOrder, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.POST("/management/departments", ah.CreateDepartment, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.GET("/management/departments/:uuid", ah.GetDepartmentDetail, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.PUT("/management/departments/:uuid", ah.UpdateDepartment, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.DELETE("/management/departments/:uuid", ah.DeleteDepartment, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.POST("/management/teams", ah.CreateTeam, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.GET("/management/roles", ah.ListRoles, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.POST("/management/roles", ah.CreateRole, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.PUT("/management/roles/:uuid", ah.UpdateRole, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.DELETE("/management/roles/:uuid", ah.DeleteRole, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.GET("/management/teams/:uuid", ah.GetTeamDetail, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.PUT("/management/teams/:uuid", ah.UpdateTeam, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.DELETE("/management/teams/:uuid", ah.DeleteTeam, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.GET("/management/settings/remind", ah.GetRemindSettings, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.PUT("/management/settings/remind", ah.UpdateRemindSettings, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.GET("/management/settings/line-works-messages", ah.GetLineWorksMessages, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.PUT("/management/settings/line-works-messages", ah.UpdateLineWorksMessages, SystemAdminAPI(), auditLogging(auditLogger, false))
	apiAuth.GET("/management/options", ah.ListManagementOptions, SystemAdminAPI(), auditLogging(auditLogger, false))
}
