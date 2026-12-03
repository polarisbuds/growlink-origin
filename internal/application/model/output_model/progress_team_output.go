package outputmodel

type ProgressTeamRowOutput struct {
	ProgressRowOutput
	DepartmentUUIDs []string `json:"departments"`
}
