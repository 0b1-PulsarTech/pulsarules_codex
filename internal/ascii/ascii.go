package ascii

func IsDigit(char byte) bool { return char >= '0' && char <= '9' }

func IsLetter(char byte) bool { return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' }

func IsIdentStart(char byte) bool {
	return char == '_' || char == '$' || IsLetter(char)
}
