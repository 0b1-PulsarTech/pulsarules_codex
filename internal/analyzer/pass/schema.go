package pass

type ParamKind uint8

const (
	KindInt ParamKind = iota + 1
	KindCount
	KindBool
	KindString
	KindStrings
	KindGlobs
	KindOpaque
)

type Loosens uint8

const (
	LoosensNever Loosens = iota
	LoosensUp
	LoosensDown
)

type ParamSpec struct {
	Name         string
	Kind         ParamKind
	Default      string
	Doc          string
	PerPath      bool
	Loosens      Loosens
	ZeroDisables bool
}

type ParamSchema interface {
	Specs() []ParamSpec
	Check(raw ParamSet) []string
}

type Field[Settings any] struct {
	spec  ParamSpec
	apply func(raw ParamSet, into *Settings) (problem string)
}

func (field Field[Settings]) PerPath() Field[Settings] {
	field.spec.PerPath = true
	return field
}

func (field Field[Settings]) LoosensWhenRaised() Field[Settings] {
	field.spec.Loosens = LoosensUp
	return field
}

func (field Field[Settings]) ZeroDisables() Field[Settings] {
	field.spec.ZeroDisables = true
	return field
}

func (field Field[Settings]) LoosensWhenLowered() Field[Settings] {
	field.spec.Loosens = LoosensDown
	return field
}

type Schema[Settings any] struct {
	fields []Field[Settings]
	cross  func(Settings) string
}

func NewSchema[Settings any](fields ...Field[Settings]) Schema[Settings] {
	return Schema[Settings]{fields: fields}
}

func (schema Schema[Settings]) Across(rule func(Settings) string) Schema[Settings] {
	schema.cross = rule
	return schema
}

func (schema Schema[Settings]) Decode(raw ParamSet) (Settings, []string) {
	var settings Settings
	var problems []string
	for _, field := range schema.fields {
		if problem := field.apply(raw, &settings); problem != "" {
			problems = append(problems, problem)
		}
	}
	if schema.cross == nil {
		return settings, problems
	}
	if problem := schema.cross(settings); problem != "" {
		problems = append(problems, problem)
	}
	return settings, problems
}

func (schema Schema[Settings]) Specs() []ParamSpec {
	specs := make([]ParamSpec, len(schema.fields))
	for idx, field := range schema.fields {
		specs[idx] = field.spec
	}
	return specs
}

func (schema Schema[Settings]) Check(raw ParamSet) []string {
	_, problems := schema.Decode(raw)
	return problems
}
