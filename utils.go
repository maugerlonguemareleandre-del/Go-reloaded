package cursus

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isWordChar(c byte) bool {
	return isLetter(c) || isDigit(c)
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n'
}

func isPunct(c byte) bool {
	return c == '.' || c == ',' || c == '!' || c == '?' || c == ':' || c == ';'
}

func isVowel(c byte) bool {
	return c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u' ||
		c == 'A' || c == 'E' || c == 'I' || c == 'O' || c == 'U'
}

func ToUpper(s string) string {
	result := []byte(s)
	for i := 0; i < len(result); i++ {
		if result[i] >= 'a' && result[i] <= 'z' {
			result[i] -= 32
		}
	}
	return string(result)
}

func ToLower(s string) string {
	result := []byte(s)
	for i := 0; i < len(result); i++ {
		if result[i] >= 'A' && result[i] <= 'Z' {
			result[i] += 32
		}
	}
	return string(result)
}

func Capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	result := []byte(ToLower(s))
	if result[0] >= 'a' && result[0] <= 'z' {
		result[0] -= 32
	}
	return string(result)
}

func splitWords(text string) []string {
	var words []string
	word := ""
	for i := 0; i < len(text); i++ {
		if isWordChar(text[i]) {
			word += string(text[i])
		} else {
			if word != "" {
				words = append(words, word)
				word = ""
			}
		}
	}
	if word != "" {
		words = append(words, word)
	}
	return words
}

func joinWords(text string, words []string) string {
	result := ""
	idx := 0
	word := ""
	for i := 0; i < len(text); i++ {
		if isWordChar(text[i]) {
			word += string(text[i])
		} else {
			if word != "" {
				if idx < len(words) {
					result += words[idx]
					idx++
				}
				word = ""
			}
			result += string(text[i])
		}
	}
	if word != "" && idx < len(words) {
		result += words[idx]
	}
	return result
}

func applyToNWords(text string, op string, n int) string {
	words := []string{}
	separators := []string{}
	sep := ""
	word := ""
	inWord := false

	for i := 0; i < len(text); i++ {
		if isWordChar(text[i]) {
			if !inWord {
				separators = append(separators, sep)
				sep = ""
				inWord = true
			}
			word += string(text[i])
		} else {
			if inWord {
				words = append(words, word)
				word = ""
				inWord = false
			}
			sep += string(text[i])
		}
	}
	if inWord {
		words = append(words, word)
		separators = append(separators, "")
	} else {
		separators = append(separators, sep)
	}

	count := 0
	for i := len(words) - 1; i >= 0 && count < n; i-- {
		switch op {
		case "up":
			words[i] = ToUpper(words[i])
		case "low":
			words[i] = ToLower(words[i])
		case "cap":
			words[i] = Capitalize(words[i])
		}
		count++
	}

	result := ""
	for i := 0; i < len(words); i++ {
		if i < len(separators) {
			result += separators[i]
		}
		result += words[i]
	}
	if len(separators) > len(words) {
		result += separators[len(separators)-1]
	}
	return result
}

func findTag(text string, tagName string) (start, end int, n int) {
	for i := 0; i < len(text); i++ {
		if text[i] != '(' {
			continue
		}
		j := i + 1
		content := ""
		for j < len(text) && text[j] != ')' {
			content += string(text[j])
			j++
		}
		if j >= len(text) {
			continue
		}
		op := ""
		numStr := ""
		readingNum := false
		for k := 0; k < len(content); k++ {
			if content[k] == ',' {
				readingNum = true
				continue
			}
			if isSpace(content[k]) {
				continue
			}
			if !readingNum {
				op += string(content[k])
			} else {
				numStr += string(content[k])
			}
		}
		if ToLower(op) != tagName {
			continue
		}
		count := 1
		if numStr != "" {
			count = 0
			for k := 0; k < len(numStr); k++ {
				if isDigit(numStr[k]) {
					count = count*10 + int(numStr[k]-'0')
				}
			}
		}
		return i, j + 1, count
	}
	return -1, -1, 0
}
