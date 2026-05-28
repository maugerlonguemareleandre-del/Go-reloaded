package cursus

func FixQuotes(text string) string {
	result := ""
	i := 0
	for i < len(text) {
		if text[i] != '\'' {
			result += string(text[i])
			i++
			continue
		}
		j := i + 1
		for j < len(text) && text[j] != '\'' {
			j++
		}
		if j >= len(text) {
			result += string(text[i])
			i++
			continue
		}
		inner := text[i+1 : j]
		start := 0
		end := len(inner)
		for start < end && isSpace(inner[start]) {
			start++
		}
		for end > start && isSpace(inner[end-1]) {
			end--
		}
		result += "'" + inner[start:end] + "'"
		i = j + 1
	}
	return result
}
