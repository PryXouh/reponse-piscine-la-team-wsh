package piscine

func LastRune(s string) rune {
	runes := []rune(s)
	if len(runes) > 0 {
		LastChar := runes[len(runes)-2]
		return LastChar
	}
	return 0
}
