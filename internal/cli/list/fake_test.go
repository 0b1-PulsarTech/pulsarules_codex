package list

func fakeSources() Sources {
	return Sources{
		Presets: func() []string { return []string{"recommended", "strict"} },
		Formats: func() []string { return []string{"dart-analyze-json", "tsc-text"} },
		PresetParam: func(string, string, string) (any, bool) {
			return nil, false
		},
	}
}
