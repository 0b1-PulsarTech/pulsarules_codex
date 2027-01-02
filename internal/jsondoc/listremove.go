package jsondoc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
)

func RemoveListEntry(raw []byte, key, entry string) (edited []byte, removed bool, err error) {
	var created []byte
	if created, err = json.Marshal([]string{entry}); err != nil {
		return raw, false, fmt.Errorf("marshal %s: %w", key, err)
	}
	edited = raw
	for {
		var found list
		if found, err = readList(edited, key); err != nil {
			return raw, false, err
		}
		at := slices.Index(found.entries, entry)
		array := found.array
		switch {
		case at < 0:
			return edited, removed, nil
		case bytes.Equal(edited[array.start:array.end], created):
			return cutMember(edited, found.root, key), true, nil
		case len(array.items) == 1 && array.items[0].comma < 0 &&
			string(edited[array.start+1:array.items[0].start]) == " ":
			edited = splice(edited, array.start+1, array.items[0].value.end, "")
		default:
			edited = cutItem(edited, array.items, at)
		}
		removed = true
	}
}

func cutMember(raw []byte, root node, key string) []byte {
	at := slices.IndexFunc(root.items, func(member item) bool { return member.key == key })
	only := root.items[at]
	if len(root.items) > 1 || only.comma >= 0 {
		return cutItem(raw, root.items, at)
	}
	before, after := raw[root.start+1:only.start], raw[only.value.end:]
	switch {
	case string(before) == " " && string(after) == " }":
		return raw[:root.start]
	case len(bytes.TrimSpace(before)) == 0:
		return splice(raw, root.start+1, only.value.end, "")
	default:
		return cutItem(raw, root.items, at)
	}
}

func cutItem(raw []byte, items []item, at int) []byte {
	target := items[at]
	from, to := target.start, target.value.end
	previous := -1
	if target.comma >= 0 {
		to = target.comma + 1
	} else if at > 0 {
		previous = items[at-1].comma
	}
	before := bytes.TrimRight(raw[:from], " \t")
	rest := bytes.TrimLeft(raw[to:], " \t")
	isOwnLine := bytes.HasSuffix(before, []byte("\n")) &&
		(bytes.HasPrefix(rest, []byte("\n")) || bytes.HasPrefix(rest, []byte("\r")))
	isLast := at > 0 && at == len(items)-1
	switch {
	case isLast && target.comma >= 0 && !isOwnLine &&
		len(bytes.TrimSpace(raw[items[at-1].comma+1:from])) == 0:
		// The comma before ours takes the place of ours, which ended the list.
		from = items[at-1].comma + 1
	case isOwnLine:
		from = len(bytes.TrimSuffix(bytes.TrimSuffix(before, []byte("\n")), []byte("\r")))
	case previous >= 0 && len(bytes.TrimSpace(raw[previous+1:from])) == 0:
		from, previous = previous, -1
	case target.comma >= 0:
		to = len(raw) - len(rest)
	}
	raw = splice(raw, from, to, "")
	if previous >= 0 {
		raw = splice(raw, previous, previous+1, "")
	}
	return raw
}
