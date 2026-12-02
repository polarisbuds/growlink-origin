package valueobject

type LineWorksMessageSenderKind int

const (
	SenderIsSystem LineWorksMessageSenderKind = iota
	SenderIsMentor
	SenderIsMentee
)

func (k LineWorksMessageSenderKind) IsValid() bool {
	switch k {
	case SenderIsSystem, SenderIsMentor, SenderIsMentee:
		return true
	default:
		return false
	}
}

func (k LineWorksMessageSenderKind) Int() int {
	return int(k)
}
