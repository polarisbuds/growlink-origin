package inputmodel

type PairingTargetInput struct {
	Kind       string `json:"kind"`
	TargetUuid string `json:"targetUuid"`
	TargetID   uint   `json:"-"`
}

type PairingInput struct {
	MentorUuid string               `json:"mentorUuid"`
	MentorID   uint                 `json:"-"`
	Targets    []PairingTargetInput `json:"targets"`
}

func (in PairingInput) ResolvedTargets() []PairingTargetInput {
	return in.Targets
}

type PairingBulkPersonInput struct {
	Uuid  string `json:"uuid"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type PairingBulkGroupInput struct {
	Mentor  PairingBulkPersonInput   `json:"mentor"`
	Mentees []PairingBulkPersonInput `json:"mentees"`
}

type PairingBulkInput struct {
	Groups []PairingBulkGroupInput `json:"groups"`
}
