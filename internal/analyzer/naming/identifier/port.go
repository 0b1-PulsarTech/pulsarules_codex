package identifier

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func checkPort(file *syntax.File, bound syntax.Name) (violation, bool) {
	isPort := bound.Name == "Port" || (file.Language == language.Go && bound.Name == "port")
	if !bound.Interface || !isPort {
		return violation{}, false
	}
	msg := fmt.Sprintf("interface %q is named for its pattern, not its role", bound.Name)
	const remedy = "name it for its role, such as Repository or Sender"
	return violation{message: msg, remedy: remedy}, true
}
