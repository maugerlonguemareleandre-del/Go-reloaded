package cursus

import "strconv"

// HexToDecimal remplace le mot avant (hex) par sa version décimale.
func HexToDecimal(text string) string {
	result := ""
	i := 0
	for i < len(text) {
		if i+5 <= len(text) && text[i:i+5] == "(hex)" {
			for len(result) > 0 && result[len(result)-1] == ' ' {
				result = result[:len(result)-1]
			}
			end := len(result)
			start := end
			for start > 0 && isWordChar(result[start-1]) {
				start--
			}
			word := result[start:end]
			before := result[:start]
			n, err := strconv.ParseInt(word, 16, 64)
			if err == nil {
				result = before + strconv.FormatInt(n, 10)
			}
			i += 5
			continue
		}
		result += string(text[i])
		i++
	}
	return result
}
