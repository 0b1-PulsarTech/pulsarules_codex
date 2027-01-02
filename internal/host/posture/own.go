package posture

import (
	"bytes"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

func page(host, text string) []byte {
	head := "<!-- " + ownedfile.Marker + "; re-run posture to update -->\n\n"
	if host == HostAntigravity {
		head = "---\ntrigger: always_on\ndescription: Engineering posture\n---\n" + head
	}
	return []byte(head + text)
}

func (read reader) own(host, path string, found []source, intent Intent) Step {
	step := Step{Host: host, Path: path, Action: ActionNone}
	held, err := inspect(path)
	if err != nil {
		return blocked(host, path, err.Error())
	}
	isOurs := bytes.Contains(held.content, []byte(ownedfile.Marker))
	if intent == IntentRemove {
		return removal(step, held, isOurs)
	}
	elsewhere := read.carrier(path, found)
	switch {
	case elsewhere != "" && isOurs:
		step.Action = ActionPresent
		step.Detail = "also in " + elsewhere + ", so it is read twice; " +
			"run posture --remove --target " + host
	case elsewhere != "":
		step.Action, step.Detail = ActionPresent, "in "+elsewhere
	case held.exists && !isOurs && read.carries(string(held.content)):
		step.Action, step.Detail = ActionPresent, "in your own file"
	case held.exists && !isOurs:
		return blocked(host, path, "a file of yours has this name; move it away")
	case bytes.Equal(held.content, ownedfile.Stamp(page(host, read.text))):
		step.Detail = "up to date"
	case held.isLink:
		return blocked(host, path, "it is a link; left it alone")
	case held.isLocked():
		return blocked(host, path, "read-only")
	default:
		step.Action = ActionWrite
	}
	return step
}

func removal(step Step, held file, isOurs bool) Step {
	switch {
	case !isOurs:
		step.Detail = "nothing of ours"
	case held.isLink:
		return blocked(step.Host, step.Path, "it is a link; remove it by hand")
	case held.isLocked():
		return blocked(step.Host, step.Path, "read-only")
	default:
		step.Action = ActionRemove
	}
	return step
}

func applyOwn(step Step, text string, ledger *ownedfile.Ledger) error {
	keep := ownedfile.Keeping{Mode: disk.ModeFilePrivate}
	var done ownedfile.Ledger
	var err error
	if step.Action == ActionRemove {
		_, done, err = ownedfile.RemoveKeeping(step.Path, keep)
	} else {
		_, done, err = ownedfile.WriteKeeping(step.Path, page(step.Host, text), keep)
	}
	ledger.BackedUp = append(ledger.BackedUp, done.BackedUp...)
	return err
}
