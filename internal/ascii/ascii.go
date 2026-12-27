package ascii

func IsDigit(char byte) bool { return char >= '0' && char <= '9' }

func IsLetter(char byte) bool { return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' }

func IsIdentStart(char byte) bool {
	return char == '_' || char == '$' || IsLetter(char)
}

func IsSpace(char byte) bool {
	return char == ' ' || char == '\t' || char == '\r' || char == '\n'
}

func IsScreaming(name string) bool {
	if name == "" || name[0] < 'A' || name[0] > 'Z' {
		return false
	}
	for _, char := range []byte(name) {
		isUpper := char >= 'A' && char <= 'Z'
		if !isUpper && !IsDigit(char) && char != '_' {
			return false
		}
	}
	return true
}
