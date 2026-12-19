package profile

type Name string

const (
	Full        Name = ""
	Coordinator Name = "coordinator"
)

func Parse(raw string) (Name, bool) {
	switch name := Name(raw); name {
	case Full, Coordinator:
		return name, true
	default:
		return Full, false
	}
}
