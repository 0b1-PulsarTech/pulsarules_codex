package nolint

import (
	"slices"
	"strings"
)

func standardLinters() []string {
	return []string{"errcheck", "govet", "ineffassign", "staticcheck", "unused"}
}

func fastLinters() []string {
	return strings.Fields(`asciicheck bidichk copyloopvar cyclop decorder depguard dogsled dupl
		dupword embeddedstructfieldcheck funcorder funlen gocheckcompilerdirectives gochecknoinits
		gocognit gocyclo godoclint godot godox goheader gomoddirectives gomodguard gomodguard_v2
		goprintffuncname grouper inamedparam ineffassign interfacebloat iotamixing lll maintidx
		misspell mnd nakedret nestif nlreturn nolintlint nosprintfhostport promlinter tagalign
		testableexamples testpackage unqueryvet usestdlibvars whitespace wsl`)
}

func allLinters() []string {
	// The golangci-lint 2.16 set; a newer linter counts once the config enables it by name.
	rest := strings.Fields(`arangolint asasalint bodyclose canonicalheader clickhouselint
		containedctx contextcheck durationcheck err113 errchkjson errname errorlint exhaustive
		exhaustruct exhaustruct_v5 exptostd fatcontext forbidigo forcetypeassert ginkgolinter
		gochecknoglobals gochecksumtype goconst gocritic gosec gosmopolitan iface importas
		intrange ireturn loggercheck makezero mirror modernize musttag nilerr nilnesserr nilnil
		noctx noinlineerr nonamedreturns paralleltest perfsprint prealloc predeclared
		protogetter reassign recvcheck revive rowserrcheck sloglint spancheck sqlclosecheck
		tagliatelle testifylint thelper tparallel unconvert unparam usetesting varnamelen
		wastedassign wrapcheck wsl_v5 zerologlint`)
	return slices.Concat(standardLinters(), fastLinters(), rest, formatters())
}

func formatters() []string {
	return []string{"gci", "gofmt", "gofumpt", "goimports", "golines", "swaggo"}
}

func canonicalLinter(name string) string {
	switch name {
	case "gas":
		return "gosec"
	case "vet", "vetshadow":
		return "govet"
	case "gosimple", "stylecheck":
		return "staticcheck"
	case "goerr113":
		return "err113"
	case "gomnd":
		return "mnd"
	case "logrlint":
		return "loggercheck"
	}
	return name
}
