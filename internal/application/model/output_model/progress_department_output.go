package outputmodel

type ProgressDepartmentTableOutput struct {
	Rows []ProgressDepartmentRowOutput `json:"rows"`
}

type ProgressDepartmentRowOutput struct {
	ProgressRowOutput
	Teams []ProgressTeamRowOutput `json:"teams"`
}

type ProgressRowOutput struct {
	UUID             string  `json:"uuid"`
	Name             string  `json:"name"`
	Depth            int     `json:"depth"`
	IsTotal          bool    `json:"isTotal"`
	UserCount        int     `json:"userCount"`
	PairCount        int     `json:"pairCount"`
	NotDoneCount     int     `json:"notDoneCount"`
	SubmittedCount   int     `json:"submittedCount"`
	SubmittedPercent float64 `json:"submittedPercent"`
	DoneCount        int     `json:"doneCount"`
	DonePercent      float64 `json:"donePercent"`
	PairDonePercent  float64 `json:"pairDonePercent"`
	PlanDonePercent  float64 `json:"planDonePercent"`
}

type ProgressDepartmentDetailOutput struct {
	UUID     string                                      `json:"uuid"`
	Name     string                                      `json:"name"`
	Pairings []ProgressDepartmentDetailPairMeetingOutput `json:"pairings"`
}

type ProgressDepartmentDetailPairMeetingOutput struct {
	MentorName        string  `json:"mentorName"`
	MentorUUID        string  `json:"mentorUuid,omitempty"`
	MentorIconURI     *string `json:"mentorIconUri"`
	MentorIsSuspended bool    `json:"mentorIsSuspended"`
	MentorIsDeleted   bool    `json:"mentorIsDeleted"`
	MenteeName        string  `json:"menteeName"`
	MenteeUUID        string  `json:"menteeUuid,omitempty"`
	MenteeIconURI     *string `json:"menteeIconUri"`
	MenteeIsSuspended bool    `json:"menteeIsSuspended"`
	MenteeIsDeleted   bool    `json:"menteeIsDeleted"`
	Status            string  `json:"status"`
	ImplementedAt     string  `json:"implementedAt"`
}
