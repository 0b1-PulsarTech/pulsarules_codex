package docs

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"

func ExemptFunctions(sites []syntax.DocSite) []syntax.DocSite {
	exempted := make([]syntax.DocSite, len(sites))
	for idx, site := range sites {
		site.Exempt = site.Exempt ||
			(site.Kind != syntax.DocType && site.Kind != syntax.DocModule)
		exempted[idx] = site
	}
	return exempted
}
