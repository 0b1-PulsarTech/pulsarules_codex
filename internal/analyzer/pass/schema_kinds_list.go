package pass

import "strings"

func Strings[Settings any](
	name, doc string, fallback []string, set func(*Settings, []string),
) Field[Settings] {
	spec := ParamSpec{
		Name: name, Kind: KindStrings, Default: strings.Join(fallback, ","), Doc: doc,
	}
	return stringsField(spec, fallback, set)
}

func Extensions[Settings any](
	fallback []string, fallbackDoc string, set func(*Settings, []string),
) Field[Settings] {
	spec := ParamSpec{
		Name: ParamExtensions, Kind: KindStrings, Default: fallbackDoc,
		Doc: "file extensions the analyzer reads",
	}
	return stringsField(spec, fallback, set)
}

func stringsField[Settings any](
	spec ParamSpec, fallback []string, set func(*Settings, []string),
) Field[Settings] {
	return Field[Settings]{
		spec: spec,
		apply: func(raw ParamSet, into *Settings) string {
			if !isStringList(raw[spec.Name]) {
				set(into, fallback)
				return spec.Name + ": want a list of strings"
			}
			set(into, raw.Strings(spec.Name, fallback))
			return ""
		},
	}
}

func isStringList(raw any) bool {
	switch typed := raw.(type) {
	case nil, []string, string:
		return true
	case []any:
		for _, item := range typed {
			if _, isText := item.(string); !isText {
				return false
			}
		}
		return true
	}
	return false
}

func GlobList[Settings any](
	name, doc string, fallback []string, set func(*Settings, Globs),
) Field[Settings] {
	spec := ParamSpec{
		Name: name, Kind: KindGlobs, Default: strings.Join(fallback, ","), Doc: doc,
	}
	return Field[Settings]{
		spec: spec,
		apply: func(raw ParamSet, into *Settings) string {
			if !isStringList(raw[name]) {
				set(into, nil)
				return name + ": want a list of strings"
			}
			patterns, problems := ParamSet{name: raw.Strings(name, fallback)}.Globs(name)
			set(into, patterns)
			return strings.Join(problems, "; ")
		},
	}
}

func Opaque[Settings, Value any](
	name, doc, fallbackDoc string,
	decode func(raw any) (Value, string),
	set func(*Settings, Value),
) Field[Settings] {
	return Field[Settings]{
		spec: ParamSpec{Name: name, Kind: KindOpaque, Default: fallbackDoc, Doc: doc},
		apply: func(raw ParamSet, into *Settings) string {
			value, isSet := raw[name]
			if !isSet {
				return ""
			}
			decoded, problem := decode(value)
			if problem != "" {
				return name + ": " + problem
			}
			set(into, decoded)
			return ""
		},
	}
}
