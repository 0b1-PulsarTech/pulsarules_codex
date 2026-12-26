package staledoc

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type owner struct {
	code pass.Globs
	docs []string
}

type settings struct{ owners []owner }

func schema() pass.Schema[settings] {
	return pass.NewSchema(pass.Opaque(
		"owners",
		"the pages that describe each part of the code, as {code: globs, docs: paths}; "+
			"none keeps the analyzer idle",
		"none", decodeOwners,
		func(cfg *settings, value []owner) { cfg.owners = value },
	))
}

func decodeOwners(raw any) ([]owner, string) {
	items, isList := raw.([]any)
	if !isList {
		return nil, "want a list of {code, docs} maps"
	}
	owners := make([]owner, 0, len(items))
	for idx, item := range items {
		decoded, problem := decodeOwner(item)
		if problem != "" {
			return nil, fmt.Sprintf("entry %d: %s", idx, problem)
		}
		owners = append(owners, decoded)
	}
	return owners, ""
}

func decodeOwner(item any) (owner, string) {
	const (
		keyCode = "code"
		keyDocs = "docs"
	)
	fields, isMap := item.(map[string]any)
	if !isMap {
		return owner{}, "want a {code, docs} map"
	}
	for key, value := range fields {
		if key != keyCode && key != keyDocs {
			return owner{}, fmt.Sprintf("unknown key %q", key)
		}
		if !isTextList(value) {
			return owner{}, key + ": want a list of strings"
		}
	}
	params := pass.ParamSet(fields)
	code, problems := params.Globs(keyCode)
	if len(problems) > 0 {
		return owner{}, strings.Join(problems, "; ")
	}
	docs := params.Strings(keyDocs, nil)
	if len(code) == 0 || len(docs) == 0 {
		return owner{}, "code and docs each need at least one entry"
	}
	for idx, doc := range docs {
		docs[idx] = path.Clean(doc)
	}
	return owner{code: code, docs: docs}, ""
}

func isTextList(value any) bool {
	items, isList := value.([]any)
	return isList && !slices.ContainsFunc(items, func(item any) bool {
		text, isText := item.(string)
		return !isText || strings.TrimSpace(text) == ""
	})
}
