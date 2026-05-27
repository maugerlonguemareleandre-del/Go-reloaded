package cursus

func ToCapitalize(text string) string {
	for {
		start, end, n := findTag(text, "cap")
		if start == -1 {
			break
		}
		before := text[:start]
		for len(before) > 0 && before[len(before)-1] == ' ' {
			before = before[:len(before)-1]
		}
		after := text[end:]
		for len(after) > 0 && after[0] == ' ' {
			after = after[1:]
		}
		before = applyToNWords(before, "cap", n)
		if after != "" {
			text = before + " " + after
		} else {
			text = before
		}
	}
	return text
}
