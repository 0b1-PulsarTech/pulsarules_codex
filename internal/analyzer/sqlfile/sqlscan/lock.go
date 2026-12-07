package sqlscan

func HasLock(tokens []Token) bool {
	for idx := 0; idx+1 < len(tokens); idx++ {
		if tokens[idx].Is("FOR") && (tokens[idx+1].Is("UPDATE") ||
			tokens[idx+1].Is("NO") || tokens[idx+1].Is("SHARE") || tokens[idx+1].Is("KEY")) {
			return true
		}
	}
	return false
}
