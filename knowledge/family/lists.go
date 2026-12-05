package family

type listKind struct {
	name   string
	first  string
	rest   string
	picked func(Concept) []entry
}

func (gen generator) forbidden(em *emitter) error {
	return gen.list(em, listKind{
		name: "forbidden", first: "- ", rest: "  ",
		picked: func(concept Concept) []entry { return concept.Forbidden },
	})
}

func (gen generator) validation(em *emitter) error {
	return gen.list(em, listKind{
		name: "validation", first: "- [ ] ", rest: "  ",
		picked: func(concept Concept) []entry { return concept.Check },
	})
}

func (gen generator) list(em *emitter, kind listKind) error {
	return em.section(kind.name, Origin{Path: gen.base.Path}, func(sub *emitter) error {
		for _, item := range gen.resolved {
			if item.isNumbered() {
				if err := gen.entries(
					sub,
					gen.base.Path,
					kind,
					kind.picked(item.Base),
				); err != nil {
					return err
				}
			}
			if err := gen.entries(sub, gen.lang.Path, kind, kind.picked(item.Lang)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (gen generator) entries(em *emitter, path string, kind listKind, list []entry) error {
	for _, one := range list {
		if err := em.expandAll(gen.from(path, one), kind.first, kind.rest); err != nil {
			return err
		}
	}
	return nil
}
