package pass

import "strconv"

type numberRule struct {
	isInRange func(int) bool
	want      string
}

func Int[Settings any](
	name, doc string, fallback int, set func(*Settings, int),
) Field[Settings] {
	spec := ParamSpec{Name: name, Kind: KindInt, Default: strconv.Itoa(fallback), Doc: doc}
	rule := numberRule{
		isInRange: func(value int) bool { return value > 0 },
		want:      "a whole number above 0",
	}
	return numberField(spec, fallback, rule, set)
}

func Count[Settings any](
	name, doc string, fallback int, set func(*Settings, int),
) Field[Settings] {
	spec := ParamSpec{Name: name, Kind: KindCount, Default: strconv.Itoa(fallback), Doc: doc}
	rule := numberRule{
		isInRange: func(value int) bool { return value >= 0 }, want: "a whole number, 0 or more",
	}
	return numberField(spec, fallback, rule, set)
}

func numberField[Settings any](
	spec ParamSpec, fallback int, rule numberRule, set func(*Settings, int),
) Field[Settings] {
	return Field[Settings]{
		spec: spec,
		apply: func(raw ParamSet, into *Settings) string {
			if _, isSet := raw[spec.Name]; !isSet {
				set(into, fallback)
				return ""
			}
			value, isNumber := raw.number(spec.Name)
			if !isNumber || !rule.isInRange(value) {
				set(into, fallback)
				return spec.Name + ": want " + rule.want
			}
			set(into, value)
			return ""
		},
	}
}

func Bool[Settings any](
	name, doc string, fallback bool, set func(*Settings, bool),
) Field[Settings] {
	spec := ParamSpec{Name: name, Kind: KindBool, Default: strconv.FormatBool(fallback), Doc: doc}
	return Field[Settings]{
		spec: spec,
		apply: func(raw ParamSet, into *Settings) string {
			value, isSet := raw[name]
			if !isSet {
				set(into, fallback)
				return ""
			}
			parsed, isValid := parseBool(value)
			if !isValid {
				set(into, fallback)
				return name + ": want true or false"
			}
			set(into, parsed)
			return ""
		},
	}
}

func parseBool(raw any) (value, isValid bool) {
	switch typed := raw.(type) {
	case bool:
		return typed, true
	case string:
		parsed, err := strconv.ParseBool(typed)
		return parsed, err == nil
	}
	return false, false
}

func Text[Settings any](
	name, doc, fallback string, set func(*Settings, string),
) Field[Settings] {
	return Field[Settings]{
		spec: ParamSpec{Name: name, Kind: KindString, Default: fallback, Doc: doc},
		apply: func(raw ParamSet, into *Settings) string {
			value, isSet := raw[name]
			if !isSet {
				set(into, fallback)
				return ""
			}
			text, isText := value.(string)
			if !isText {
				set(into, fallback)
				return name + ": want a string"
			}
			set(into, text)
			return ""
		},
	}
}
