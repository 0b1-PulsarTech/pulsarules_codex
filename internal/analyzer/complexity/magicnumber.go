package complexity

func defaultAllowedNumbers() []string {
	return []string{
		"0", "1", "-1", "0.0", "1.0",
		"2", "10", "60", "100", "1000", "3600", "86400",
		"255", "256", "1024", "1025",
	}
}
