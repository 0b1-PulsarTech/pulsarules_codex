package config

func PresetParam(presetName, analyzerID, param string) (any, bool) {
	for _, listed := range presetTable() {
		if listed.name != presetName || listed.analyzers == nil {
			continue
		}
		value, found := listed.analyzers()[analyzerID].Params[param]
		return value, found
	}
	return nil, false
}
