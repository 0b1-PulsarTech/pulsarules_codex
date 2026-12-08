package corrections

import (
	"cmp"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/correction"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
)

func KnownFrom(listings []registry.Listing) []correction.Known {
	seen := make(map[correction.Known]struct{}, len(listings))
	for _, listing := range listings {
		seen[correction.Known{ID: listing.ID, Kind: correction.KindAnalyzer}] = struct{}{}
		if listing.Rule != "" {
			seen[correction.Known{ID: listing.Rule, Kind: correction.KindRule}] = struct{}{}
		}
	}
	known := make([]correction.Known, 0, len(seen))
	for entry := range seen {
		known = append(known, entry)
	}
	slices.SortFunc(known, func(left, right correction.Known) int {
		return cmp.Compare(left.ID, right.ID)
	})
	return known
}
