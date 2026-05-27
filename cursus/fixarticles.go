package cursus

func FixArticles(text string) string {
	words := splitWords(text)
	for i := 0; i < len(words)-1; i++ {
		if ToLower(words[i]) == "a" {
			next := words[i+1]
			if len(next) > 0 && (isVowel(next[0]) || next[0] == 'h' || next[0] == 'H') {
				if words[i] == "A" {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		}
	}
	return joinWords(text, words)
}
