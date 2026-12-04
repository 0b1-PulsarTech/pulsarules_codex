package pyfacts

import (
	"testing"

	"github.com/odvcencio/gotreesitter/grammars/python"
)

func TestKindsExistInGrammar(t *testing.T) {
	t.Parallel()

	lang := python.Language()
	for _, kind := range kinds() {
		if _, ok := lang.SymbolByName(kind); !ok {
			t.Errorf("node kind %q is not in the python grammar", kind)
		}
	}
	for _, field := range fields() {
		if _, ok := lang.FieldByName(field); !ok {
			t.Errorf("field %q is not in the python grammar", field)
		}
	}
}
