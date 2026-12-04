package treesyntax

import (
	"fmt"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"
)

func parse(source []byte) (*ts.Tree, error) {
	const budgetBytes = 128 << 20
	parser := ts.NewParser(python.Language())
	parser.SetMemoryBudgetBytes(budgetBytes)
	tree, err := parser.ParseStrict(source)
	if err != nil {
		return nil, fmt.Errorf("parse python: %w", err)
	}
	return tree, nil
}
