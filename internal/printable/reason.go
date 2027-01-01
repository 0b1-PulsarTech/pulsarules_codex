package printable

import "strings"

func Reason(text string) string {
	const maxReasonBytes = 240

	return Head(strings.Join(strings.Fields(text), " "), maxReasonBytes)
}
