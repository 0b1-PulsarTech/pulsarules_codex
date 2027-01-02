package ownedfile

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
)

type Keeping struct {
	Region  Region
	Trailer Region
	Retired []byte
	Adopt   func(old []byte) []byte
	Mode    fs.FileMode
}

type heldFile struct {
	content, inside   []byte
	body, trailer     []byte
	target            string
	mode              fs.FileMode
	exists, hasRegion bool
	isOurs, isEdited  bool
}

func (keep Keeping) read(path string) (held heldFile, err error) {
	held.mode = keep.Mode
	held.content, held.exists, err = readExisting(path)
	if err != nil {
		return held, fmt.Errorf("check %q: %w", path, err)
	}
	held.target = FollowLinks(path)
	if !held.exists {
		return held, nil
	}
	if err = keep.cutTrailer(&held); err != nil {
		return held, fmt.Errorf("check %q: %w", path, err)
	}
	var stat fs.FileInfo
	if stat, err = os.Stat(held.target); err != nil {
		return held, fmt.Errorf("check %q: %w", path, err)
	}
	held.mode = stat.Mode().Perm()
	var bare []byte
	if bare, err = keep.empty(&held); err != nil {
		return held, fmt.Errorf("check %q: %w", path, err)
	}
	// Judged with the section emptied, so nothing the user writes there claims the file.
	at := markerAt(bare)
	held.isOurs = at >= 0
	// Only an intact hash proves nobody wrote outside the section.
	held.isEdited = held.isOurs &&
		(!bytes.HasPrefix(bare[at+len(Marker):], []byte(hashTag)) || editedAt(bare, at))
	return held, nil
}

func (keep Keeping) empty(held *heldFile) (bare []byte, err error) {
	if keep.Region == (Region{}) {
		return held.body, nil
	}
	held.inside, held.hasRegion, err = keep.Region.Inside(held.body)
	if err != nil || !held.hasRegion {
		return held.body, err
	}
	return keep.Region.Replace(held.body, nil)
}

func (keep Keeping) isRetired(inside []byte) bool {
	// An editor or a checkout may rewrite the line endings of text nobody touched.
	return bytes.Equal(bytes.ReplaceAll(inside, []byte("\r\n"), []byte("\n")), keep.Retired)
}

func (keep Keeping) render(body []byte, held heldFile) ([]byte, error) {
	if keep.Region == (Region{}) {
		return keep.withTrailer(Stamp(body), held), nil
	}
	var inside []byte
	switch {
	case held.hasRegion:
		// Text we once wrote there ourselves is not the user's, so it goes.
		if !keep.isRetired(held.inside) {
			inside = held.inside
		}
	case held.isEdited && keep.Adopt != nil:
		if adopted := keep.Adopt(held.body); len(adopted) > 0 {
			inside = adopted
		}
	}
	bare, err := keep.Region.Replace(body, nil)
	if err != nil {
		return nil, err
	}
	page, err := keep.Region.Replace(Stamp(bare), inside)
	if err != nil {
		return nil, err
	}
	return keep.withTrailer(page, held), nil
}

func WriteKeeping(path string, body []byte, keep Keeping) (Outcome, Ledger, error) {
	var ledger Ledger
	held, err := keep.read(path)
	if err != nil {
		return Kept, ledger, err
	}
	isSectionAlone := held.hasRegion && keep.Region.Only(held.content)
	isTrailerAlone := held.trailer != nil && len(bytes.TrimSpace(held.body)) == 0
	if held.exists && !held.isOurs && !isSectionAlone && !isTrailerAlone {
		return Kept, ledger, nil
	}
	page, err := keep.render(body, held)
	if err != nil {
		return Kept, ledger, fmt.Errorf("render %q: %w", path, err)
	}
	if err = disk.MakePrivateDir(filepath.Dir(path)); err != nil {
		return Kept, ledger, err
	}
	if held.isEdited && !bytes.Equal(page, held.content) {
		err = keep.copyAside(path, held, &ledger, "move what you need into the project section")
		if err != nil {
			return Kept, ledger, err
		}
	}
	if err = disk.WriteFileAtomic(held.target, page, held.mode); err != nil {
		return Kept, ledger, err
	}
	return written, ledger, nil
}

func RemoveKeeping(path string, keep Keeping) (Outcome, Ledger, error) {
	var ledger Ledger
	held, err := keep.read(path)
	if err != nil {
		return Kept, ledger, err
	}
	if !held.isOurs {
		return Kept, ledger, nil
	}
	if held.isEdited {
		err = keep.copyAside(path, held, &ledger, "copy back what you still need")
		if err != nil {
			return Kept, ledger, err
		}
	}
	hasOwnText := len(bytes.TrimSpace(held.inside)) > 0 && !keep.isRetired(held.inside)
	if !hasOwnText && held.trailer != nil {
		if err = disk.WriteFileAtomic(held.target, held.trailer, held.mode); err != nil {
			return Kept, ledger, err
		}
		ledger.addRestore("kept the posture block in " + path)
		return Kept, ledger, nil
	}
	if !hasOwnText {
		if err = os.Remove(path); err != nil {
			return Kept, ledger, fmt.Errorf("remove %q: %w", path, err)
		}
		return Removed, ledger, nil
	}
	alone := slices.Concat(
		[]byte(keep.Region.Begin+"\n"), held.inside, []byte(keep.Region.End+"\n"),
	)
	if err = disk.WriteFileAtomic(held.target, alone, held.mode); err != nil {
		return Kept, ledger, err
	}
	return Trimmed, ledger, nil
}
