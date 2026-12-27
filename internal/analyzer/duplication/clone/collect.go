package clone

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/wordscan"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type site struct {
	file, unit, name, ref string
	line                  int
}

type group struct {
	sites []site
}

type groupKey struct {
	lang     language.ID
	hash     string
	bindings string
	isTest   bool
}

type pending struct {
	file *syntax.File
	fn   syntax.Function
	unit string
}

type scanState struct {
	ctx          *pass.Context
	cfg          settings
	own          ownNames
	modules      moduleIndex
	seen         map[string]bool
	pending      map[groupKey][]pending
	pendingOrder []groupKey
	grouped      map[groupKey]*group
	groupOrder   []groupKey
}

func (item group) units() []string {
	units := make([]string, 0, len(item.sites))
	for _, found := range item.sites {
		if !slices.Contains(units, found.unit) {
			units = append(units, found.unit)
		}
	}
	slices.Sort(units)
	return units
}

func (item group) others(self site) []string {
	var rows []string
	for _, found := range item.sites {
		if found != self {
			rows = append(rows, found.ref)
		}
	}
	return rows
}

func collect(ctx *pass.Context, cfg settings) []group {
	state := &scanState{
		ctx:     ctx,
		cfg:     cfg,
		own:     ownNames{},
		modules: newModuleIndex(ctx.Sources),
		seen:    map[string]bool{},
		pending: map[groupKey][]pending{},
		grouped: map[groupKey]*group{},
	}
	state.gather()
	state.addUnseenSiblings()
	for _, key := range state.pendingOrder {
		items := state.pending[key]
		if distinctUnits(items) < 2 {
			continue
		}
		for _, item := range items {
			state.addItem(key, item)
		}
	}
	return state.groups()
}

func (state *scanState) gather() {
	needs := syntax.CapFunctions | syntax.CapFingerprint | syntax.CapNames |
		syntax.CapImports | syntax.CapComments
	for file := range state.ctx.RepoUnits(needs) {
		state.seen[file.Path] = true
		state.own.add(file)
		if !isCandidateFile(state.ctx, file.Path) {
			continue
		}
		isTest := state.ctx.TestClassifier.IsTest(file.Path)
		if isTest && state.cfg.minTestPackages == 0 {
			continue
		}
		unit := unitOf(file)
		for _, fn := range file.Functions {
			if !isCandidate(file, fn, state.cfg) {
				continue
			}
			key := groupKey{lang: file.Language, hash: fn.Fingerprint, isTest: isTest}
			if _, known := state.pending[key]; !known {
				state.pendingOrder = append(state.pendingOrder, key)
			}
			state.pending[key] = append(state.pending[key], pending{file: file, fn: fn, unit: unit})
		}
	}
}

func distinctUnits(items []pending) int {
	units := make([]string, 0, len(items))
	for _, item := range items {
		if !slices.Contains(units, item.unit) {
			units = append(units, item.unit)
		}
	}
	return len(units)
}

func (state *scanState) addItem(key groupKey, item pending) {
	src, ok := state.ctx.Sources.Read(item.file.Path)
	if !ok {
		return
	}
	text := functionText(item.file, item.fn, src)
	names, size := wordscan.Measure(item.file.Language, text)
	if size < state.cfg.minWords {
		return
	}
	names = outerNames(item, withStores(item.file, names), text)
	if state.own.crossedBy(item.file, names) {
		return
	}
	finalKey := groupKey{
		lang: key.lang, hash: key.hash, isTest: key.isTest,
		bindings: bindingsOf(item.file, names, state.modules),
	}
	itemGroup := state.grouped[finalKey]
	if itemGroup == nil {
		itemGroup = &group{}
		state.grouped[finalKey] = itemGroup
		state.groupOrder = append(state.groupOrder, finalKey)
	}
	itemGroup.sites = append(itemGroup.sites, site{
		file: item.file.Path, unit: item.unit, name: item.fn.Name, line: item.fn.Line,
		ref: fmt.Sprintf("%s:%d", item.file.Path, item.fn.Line),
	})
}

func (state *scanState) groups() []group {
	groups := make([]group, 0, len(state.groupOrder))
	for _, key := range state.groupOrder {
		item := *state.grouped[key]
		threshold := state.cfg.minPackages
		if key.isTest {
			threshold = state.cfg.minTestPackages
		}
		if len(item.units()) < threshold {
			continue
		}
		slices.SortFunc(item.sites, func(left, right site) int {
			return strings.Compare(left.ref, right.ref)
		})
		groups = append(groups, item)
	}
	return groups
}
