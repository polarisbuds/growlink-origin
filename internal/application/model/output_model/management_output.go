package outputmodel

type UserDepartmentAssignmentOutput struct {
	DepartmentName string `json:"departmentName"`
	DepartmentUUID string `json:"departmentUuid"`
	RoleUUID       string `json:"roleUuid"`
}

type UserTeamAssignmentOutput struct {
	TeamUUID string `json:"teamUuid"`
	IsLeader bool   `json:"isLeader"`
}

type ManagementUsersPageOutput struct {
	Items    []ManagementUserOutput `json:"items"`
	Total    int                    `json:"total"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"pageSize"`
}

type ManagementUserOutput struct {
	UUID           string                           `json:"uuid"`
	Name           string                           `json:"name"`
	Email          string                           `json:"email"`
	ImageURI       *string                          `json:"imageUri,omitempty"`
	Authority      string                           `json:"authority"`
	SystemRole     string                           `json:"systemRole"`
	DepartmentUUID string                           `json:"departmentUuid"`
	DepartmentName string                           `json:"departmentName"`
	RoleUUID       string                           `json:"roleUuid"`
	RoleName       string                           `json:"roleName"`
	Departments    []UserDepartmentAssignmentOutput `json:"departments"`
	Teams          []UserTeamAssignmentOutput       `json:"teams"`
	Suspended      bool                             `json:"suspended"`
	Deleted        bool                             `json:"deleted"`
}

type OrgTreeNodeOutput struct {
	Kind            string `json:"kind"`
	UUID            string `json:"uuid"`
	Name            string `json:"name"`
	Depth           int    `json:"depth"`
	ParentUUID      string `json:"parentUuid,omitempty"`
	LeaderName      string `json:"leaderName,omitempty"`
	LeaderRole      string `json:"leaderRole,omitempty"`
	HeadUserName    string `json:"headUserName,omitempty"`
	HeadUserRole    string `json:"headUserRole,omitempty"`
	IsRoot          bool   `json:"isRoot,omitempty"`
	MemberCount     int    `json:"memberCount,omitempty"`
	TeamMemberCount int    `json:"teamMemberCount,omitempty"`
	TeamCount       int    `json:"teamCount,omitempty"`
	DepartmentCount int    `json:"departmentCount,omitempty"`
}

type OrgMemberOutput struct {
	UserUUID  string `json:"userUuid"`
	UserName  string `json:"userName"`
	Title     string `json:"title"`
	Suspended bool   `json:"suspended"`
}

type OrgDetailOutput struct {
	Kind                 string            `json:"kind"`
	UUID                 string            `json:"uuid"`
	Name                 string            `json:"name"`
	IsRoot               bool              `json:"isRoot"`
	DepartmentUUID       string            `json:"departmentUuid,omitempty"`
	Members              []OrgMemberOutput `json:"members"`
	ChildDepartmentUUIDs []string          `json:"childDepartmentUuids"`
	TeamUUIDs            []string          `json:"teamUuids"`
	UserUUIDs            []string          `json:"userUuids"`
	MemberUUIDs          []string          `json:"memberUuids"`
	LeaderUUID           string            `json:"leaderUuid"`
	HeadUserUUID         string            `json:"headUserUuid"`
	ManagerUserUUIDs     []string          `json:"managerUserUuids"`
}

type RemindSettingsOutput struct {
	NotifyStartWeek   int    `json:"notifyStartWeek"`
	NotifyTime        string `json:"notifyTime"`
	NotifyAtMonday    bool   `json:"notifyAtMonday"`
	NotifyAtTuesday   bool   `json:"notifyAtTuesday"`
	NotifyAtWednesday bool   `json:"notifyAtWednesday"`
	NotifyAtThursday  bool   `json:"notifyAtThursday"`
	NotifyAtFriday    bool   `json:"notifyAtFriday"`
}

type LineWorksMessageOutput struct {
	No      int    `json:"no"`
	UUID    string `json:"uuid"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

type DepartmentOptionOutput struct {
	UUID   string `json:"uuid"`
	Name   string `json:"name"`
	IsRoot bool   `json:"isRoot"`
}

type TeamOptionOutput struct {
	UUID           string `json:"uuid"`
	Name           string `json:"name"`
	DepartmentName string `json:"departmentName"`
	DepartmentUUID string `json:"departmentUuid"`
}
