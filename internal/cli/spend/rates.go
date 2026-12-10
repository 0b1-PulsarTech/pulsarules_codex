package spend

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/spend"
)

func loadRates(userConfigDir string) (spend.Rates, error) {
	if userConfigDir == "" {
		return nil, nil
	}
	explicit := loader.UserFile(userConfigDir)
	if _, err := os.Stat(explicit); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	file, err := loader.New(registry.ConfigRules(), "").Load("", explicit, "")
	if err != nil {
		return nil, fmt.Errorf("read spend rates from the user config: %w", err)
	}
	return file.Spend.SpendRates(), nil
}
