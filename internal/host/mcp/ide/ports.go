package ide

type Claude interface {
	Installed() bool
	RemoveUser(name string) error
}
