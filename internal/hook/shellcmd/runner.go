package shellcmd

import (
	"slices"
	"strings"
)

// simplification: a value inside a cluster such as `sudo -nu name cmd` is read as the command.
// Upgrade path: a per-runner option table from the tool's help.
func unwrapRunner(head string, args []string) (rest []string, wrapped bool) {
	switch head {
	case "sudo":
		if hasLeadFlag(args, "-l", "-e", "-v", "-k", "-K", "--list", "--edit", "--validate") {
			return nil, false
		}
		return skipOptions(args, "-u", "-g", "-h", "-p", "-C", "-T", "-U", "-D", "-R", "-r", "-t",
			"--user", "--group", "--host", "--prompt", "--close-from", "--command-timeout",
			"--other-user", "--chdir", "--chroot", "--role", "--type"), true
	case "doas":
		return skipOptions(args, "-u", "-C"), true
	case "nohup":
		return skipOptions(args), true
	case "command":
		// `command -v name` looks the name up and runs nothing.
		if hasLeadFlag(args, "-v", "-V") {
			return nil, false
		}
		return skipOptions(args), true
	case "exec":
		return skipOptions(args, "-a"), true
	case "flock":
		return unwrapLock(args)
	default:
		return nil, false
	}
}

func hasLeadFlag(args []string, flags ...string) bool {
	return len(args) > 0 && slices.Contains(flags, args[0])
}

func unwrapLock(args []string) (rest []string, wrapped bool) {
	valued := []string{"-w", "-E", "--timeout", "--wait", "--conflict-exit-code"}
	idx := 0
	for idx < len(args) && strings.HasPrefix(args[idx], "-") {
		if slices.Contains(valued, args[idx]) {
			idx++
		}
		idx++
	}
	// The lock file may be a bare descriptor number, so no quantity is skipped here.
	if idx+1 >= len(args) {
		return nil, true
	}
	rest = args[idx+1:]
	return rest, !hasLeadFlag(rest, "-c", "--command")
}
