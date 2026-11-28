package governance

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"

func (repo *goldenRepo) RangeMessages(string) ([]vcs.Message, error) { return nil, nil }

func (repo *goldenRepo) AddedBlobs(string) ([]vcs.AddedBlob, error) { return nil, nil }

func (repo *goldenRepo) StreamBlobs([]string, int, func(string, []byte)) (vcs.Skipped, error) {
	return vcs.Skipped{}, nil
}

func (repo *goldenRepo) RangeNote(string) string { return "" }

func (repo *goldenRepo) RootSubjects() ([]string, error) { return nil, nil }

func (repo *goldenRepo) IsShallow() (bool, error) { return false, nil }

func (repo *goldenRepo) AuthorEmail() (string, error)    { return "", nil }
func (repo *goldenRepo) CommitterEmail() (string, error) { return "", nil }
