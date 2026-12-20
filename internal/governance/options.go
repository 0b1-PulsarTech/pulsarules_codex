package governance

func (sess *Session) WithInstalledSkills(installed func(id string) bool) *Session {
	sess.installed = installed
	return sess
}
