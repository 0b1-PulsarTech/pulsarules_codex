package syntax

type Caps uint64

const (
	CapFunctions Caps = 1 << iota
	CapParams
	CapParamFlags
	CapBlocks
	CapElseAfterExit
	CapElseBodyExit
	CapNumbers
	CapNames
	CapDocs
	CapImports
	CapThrows
	CapComments
	CapTypes
	CapResults
	CapRest
	CapCalls
	CapRefs
	CapFields
	CapFingerprint
	CapTestFuncs
	CapTypeDerived
	CapFirstStatement
	CapClosures
	CapNameRoles
	CapSends
	CapComparisons
	CapDeclarations
	CapScopes
	CapConstants
	CapShapes
	CapTypeFlows
	CapUnorderedLoops
	CapTypeEscapes
	CapLifetimes
	CapHeader
	CapStatements
	CapDeferredCommits
	CapErrorTexts
	CapMarkup
	CapSwallows
	CapSettings
	CapNilGuards
	CapSelfPairs
	CapDeadStatements
	CapLockedCalls
	CapHolds
	CapTwins
	CapEarlyUses
)

func (caps Caps) Has(needs Caps) bool { return caps&needs == needs }

func (caps Caps) LexerOnly() bool { return caps != 0 && caps&^CapComments == 0 }

func (caps Caps) SurvivesParseError() bool {
	return caps.LexerOnly() || (caps != 0 && caps&^(CapHeader|CapComments) == 0)
}

func (caps Caps) Missing(needs Caps) Caps { return needs &^ caps }

func (caps Caps) Names() []string {
	// One label per constant above, in declaration order: the index is the bit position.
	labels := [...]string{
		"functions", "params", "param-flags", "blocks", "else-after-exit", "else-body-exit",
		"numbers", "names", "docs", "imports", "throws", "comments", "types",
		"results", "rest", "calls", "refs", "fields", "fingerprint", "test-funcs",
		"type-derived", "first-statement", "closures", "name-roles",
		"sends",
		"comparisons", "declarations", "scopes", "constants",
		"shapes", "type-flows", "unordered-loops", "type-escapes",
		"lifetimes", "header", "statements", "deferred-commits", "error-texts", "markup",
		"swallows", "settings", "nil-guards", "self-pairs", "dead-statements", "locked-calls",
		"holds", "twins", "early-uses",
	}
	var names []string
	for idx, label := range labels {
		if caps&(1<<idx) != 0 {
			names = append(names, label)
		}
	}
	return names
}
