package treesyntax

import (
	"fmt"

	ts "github.com/odvcencio/gotreesitter"
)

func parse(source []byte, grammar *ts.Language) (*ts.Tree, error) {
	const budgetBytes = 128 << 20
	parser := ts.NewParser(grammar)
	parser.SetMemoryBudgetBytes(budgetBytes)
	tree, err := parser.ParseStrict(source)
	if err != nil {
		return nil, fmt.Errorf("parse source: %w", err)
	}
	return tree, nil
}
