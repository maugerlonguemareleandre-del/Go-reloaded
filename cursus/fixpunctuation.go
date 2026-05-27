package cursus

func FixPunctuation(text string) string {
	result := ""
	i := 0
	for i < len(text) {
		if isSpace(text[i]) {
			j := i
			for j < len(text) && isSpace(text[j]) {
				j++
			}
			if j < len(text) && isPunct(text[j]) {
				i = j
				continue
			}
			if result != "" {
				result += " "
			}
			i = j
			continue
		}
		if isPunct(text[i]) {
			group := ""
			for i < len(text) && isPunct(text[i]) {
				group += string(text[i])
				i++
			}
			result += group
			for i < len(text) && isSpace(text[i]) {
				i++
			}
			if i < len(text) {
				result += " "
			}
			continue
		}
		result += string(text[i])
		i++
	}
	return result
}
