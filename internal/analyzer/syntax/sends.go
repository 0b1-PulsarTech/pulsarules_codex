package syntax

type SelectGuard string

const (
	SendBare        SelectGuard = ""
	SendWithDefault SelectGuard = "default"
	SendInSelect    SelectGuard = "select"
)

type Send struct {
	Line        int
	Channel     string
	Guard       SelectGuard
	LoopRanged  string
	LoopBinding []string
}
