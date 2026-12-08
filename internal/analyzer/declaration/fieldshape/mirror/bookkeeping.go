package mirror

import "slices"

func plumbingFields() []string {
	return []string{"id", "active", "isactive", "enabled", "sortorder", "position", "version"}
}

func (judge Judge) isRecordField(name string) bool {
	return slices.Contains(judge.cfg.Bookkeeping, name) || slices.Contains(plumbingFields(), name)
}

func (judge Judge) onlyBookkeeping(shared map[string]bool) bool {
	domain := 0
	for name := range shared {
		if !judge.isRecordField(name) {
			domain++
		}
	}
	return domain < judge.minShared
}
