package knowledge

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

//go:embed standards
var standardsFS embed.FS

//go:embed templates/docs templates/hooks templates/skills
var templatesFS embed.FS

const ManifestFile = "standards/guarantee.manifest"

func Load(root string) (*Index, templates.Set, error) {
	if root == "" {
		return loadEmbedded()
	}
	return loadDisk(filepath.Join(root, "knowledge"))
}

func loadEmbedded() (*Index, templates.Set, error) {
	standards, err := fs.Sub(standardsFS, "standards")
	if err != nil {
		return nil, templates.Set{}, fmt.Errorf("sub standards: %w", err)
	}
	assets, err := fs.Sub(templatesFS, "templates")
	if err != nil {
		return nil, templates.Set{}, fmt.Errorf("sub templates: %w", err)
	}
	idx, err := readIndex(standards, kindsRequired)
	if err != nil {
		return nil, templates.Set{}, fmt.Errorf("read index: %w", err)
	}
	return idx, templates.New(assets), nil
}

func loadDisk(dir string) (*Index, templates.Set, error) {
	standards := os.DirFS(filepath.Join(dir, "standards"))
	idx, err := readIndex(standards, kindsRequired)
	if err != nil {
		return nil, templates.Set{}, fmt.Errorf("read index: %w", err)
	}
	return idx, templates.New(os.DirFS(filepath.Join(dir, "templates"))), nil
}

type OverlayManifest struct {
	Name    string   `yaml:"name"`
	Version int      `yaml:"version"`
	Env     []string `yaml:"env,omitempty"`
}

type Overlay struct {
	Manifest OverlayManifest
	Index    *Index
}

func LoadOverlay(dir string) (*Overlay, error) {
	if err := rejectSymlinks(dir); err != nil {
		return nil, err
	}
	raw, err := fs.ReadFile(os.DirFS(dir), "overlay.yaml")
	if err != nil {
		return nil, fmt.Errorf("read overlay.yaml: %w", err)
	}
	var manifest OverlayManifest
	if err = safeyaml.Unmarshal(raw, &manifest); err != nil {
		return nil, fmt.Errorf("parse overlay.yaml: %w", err)
	}
	if err = manifest.validate(); err != nil {
		return nil, fmt.Errorf("overlay %q: %w", dir, err)
	}
	seen := map[string]bool{}
	manifest.Env = slices.DeleteFunc(manifest.Env, func(name string) bool {
		dup := seen[name]
		seen[name] = true
		return dup
	})
	idx, err := readOverlayIndex(os.DirFS(filepath.Join(dir, "standards")))
	if err != nil {
		return nil, fmt.Errorf("read overlay %q: %w", manifest.Name, err)
	}
	return &Overlay{Manifest: manifest, Index: idx}, nil
}

func (manifest OverlayManifest) validate() error {
	if manifest.Name == "" {
		return errors.New("empty name")
	}
	if manifest.Version != 1 {
		return fmt.Errorf("version %d, want 1", manifest.Version)
	}
	for _, name := range manifest.Env {
		if !isVariableName(name) {
			return fmt.Errorf("env entry %q is not a variable name", name)
		}
	}
	return nil
}

func isVariableName(name string) bool {
	// Names only: an entry such as KEY=value would carry a secret into a file.
	if name == "" {
		return false
	}
	for pos, char := range name {
		if isLetter(char) {
			continue
		}
		if pos == 0 || char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func isLetter(char rune) bool {
	return char >= 'A' && char <= 'Z' || char >= 'a' && char <= 'z' || char == '_'
}

func rejectSymlinks(dir string) error {
	// An overlay is self-contained: a link could pull an outside file into a skill.
	for _, path := range []string{
		filepath.Join(dir, "overlay.yaml"),
		filepath.Join(dir, "standards"),
	} {
		err := filepath.WalkDir(path, func(entry string, info fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if info.Type()&fs.ModeSymlink != 0 {
				return fmt.Errorf(
					"overlay %q holds the symlink %q; links are never followed", dir, entry,
				)
			}
			return nil
		})
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("walk overlay %q: %w", dir, err)
		}
	}
	return nil
}

func ReadManifest(root string) (raw []byte, err error) {
	if root == "" {
		if raw, err = fs.ReadFile(standardsFS, ManifestFile); err != nil {
			return nil, fmt.Errorf("read embedded manifest: %w", err)
		}
		return raw, nil
	}
	var confined *os.Root
	if confined, err = os.OpenRoot(filepath.Join(root, "knowledge")); err != nil {
		return nil, fmt.Errorf("open knowledge: %w", err)
	}
	defer func() { err = errors.Join(err, confined.Close()) }()

	if raw, err = confined.ReadFile(ManifestFile); err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	return raw, nil
}
