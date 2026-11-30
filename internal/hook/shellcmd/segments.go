package shellcmd

func Segments(command string) [][]string {
	commands := Commands(command)
	if len(commands) == 0 {
		return nil
	}
	segments := make([][]string, 0, len(commands))
	for _, cmd := range commands {
		segments = append(segments, cmd.Words)
	}
	return segments
}
