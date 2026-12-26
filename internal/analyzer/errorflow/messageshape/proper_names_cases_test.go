package messageshape

func properNameCases(prefix string) []shapeCase {
	return []shapeCase{
		{
			name: "default reports both",
			call: prefix + `ValidationError("Dify url is required.")`, want: wantBoth,
		},
		{
			name:   "listed name leaves punctuation",
			call:   prefix + `ValidationError("Dify url is required.")`,
			want:   wantPunctuation,
			params: properNames("Dify"),
		},
		{
			name:   "listed name at end",
			call:   prefix + `ValidationError("Dify")`,
			params: properNames("Dify"),
		},
		{
			name:   "listed name before period",
			call:   prefix + `ValidationError("Dify.")`,
			want:   wantPunctuation,
			params: properNames("Dify"),
		},
		{
			name:   "listed name must not match a prefix word",
			call:   prefix + `ValidationError("Redistribute the load")`,
			want:   wantCapital,
			params: properNames("Redis"),
		},
		{
			name:   "two word name",
			call:   prefix + `ValidationError("Acme Tools failed")`,
			params: properNames("Acme Tools"),
		},
		{
			name:   "two word name must not split a word",
			call:   prefix + `ValidationError("Acme Toolset failed")`,
			want:   wantCapital,
			params: properNames("Acme Tools"),
		},
		{
			name:   "name case differs",
			call:   prefix + `ValidationError("Acme Tools failed")`,
			want:   wantCapital,
			params: properNames("Acme tools"),
		},
		{
			name:   "name case matches",
			call:   prefix + `ValidationError("Acme tools failed")`,
			params: properNames("Acme tools"),
		},
		{
			name:   "name after label",
			call:   prefix + `ValidationError("Acme Tools | Dify url is required.")`,
			want:   wantPunctuation,
			params: properNames("Dify"),
		},
	}
}
