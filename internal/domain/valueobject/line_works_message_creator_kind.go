package valueobject

type LineWorksMessageSenderKind int

const (
	SenderIsSystem LineWorksMessageSenderKind = iota
	SenderIsMentor
	SenderIsMentee
)
