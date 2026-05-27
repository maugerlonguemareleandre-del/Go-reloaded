package main

import (
	"cursus/cursus"
	"fmt"
)

func process(text string) string {
	text = cursus.HexToDecimal(text)
	text = cursus.BinToDecimal(text)
	text = cursus.ToUpperCase(text)
	text = cursus.ToLowerCase(text)
	text = cursus.ToCapitalize(text)
	text = cursus.FixPunctuation(text)
	text = cursus.FixQuotes(text)
	text = cursus.FixArticles(text)
	return text
}

type testCase struct {
	name     string
	input    string
	expected string
}

func main() {
	tests := []testCase{
		{
			name:     "hex conversion",
			input:    "1E (hex) files had been added",
			expected: "30 files had been added",
		},
		{
			name:     "bin conversion",
			input:    "It has been 10 (bin) years",
			expected: "It has been 2 years",
		},
		{
			name:     "up single word",
			input:    "ready, set, go (up)",
			expected: "ready, set, GO",
		},
		{
			name:     "low single word",
			input:    "I should stop SHOUTING (low)",
			expected: "I should stop shouting",
		},
		{
			name:     "cap single word",
			input:    "Welcome to the Brooklyn bridge (cap)",
			expected: "Welcome to the Brooklyn Bridge",
		},
		{
			name:     "up with count",
			input:    "This is so exciting (up, 2)",
			expected: "This is SO EXCITING",
		},
		{
			name:     "low with count",
			input:    "IT WAS THE (low, 3) winter of despair",
			expected: "it was the winter of despair",
		},
		{
			name:     "cap with count",
			input:    "it was the age of foolishness (cap, 6)",
			expected: "It Was The Age Of Foolishness",
		},
		{
			name:     "punctuation spaces",
			input:    "I was sitting over there ,and then BAMM !!",
			expected: "I was sitting over there, and then BAMM!!",
		},
		{
			name:     "punctuation group ellipsis",
			input:    "Punctuation tests are ... kinda boring ,what do you think ?",
			expected: "Punctuation tests are... kinda boring, what do you think?",
		},
		{
			name:     "single quotes single word",
			input:    "I am exactly as described: 'magnificent'",
			expected: "I am exactly as described: 'magnificent'",
		},
		{
			name:     "single quotes multiple words",
			input:    "As Elton John said: 'I am the most famous gay man in the world'",
			expected: "As Elton John said: 'I am the most famous gay man in the world'",
		},
		{
			name:     "article a to an vowel",
			input:    "There it was. A amazing rock!",
			expected: "There it was. An amazing rock!",
		},
		{
			name:     "article a to an h",
			input:    "There is no greater agony than bearing a untold story inside you.",
			expected: "There is no greater agony than bearing an untold story inside you.",
		},
		{
			name:     "full sample test",
			input:    "it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair.",
			expected: "It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair.",
		},
		{
			name:     "hex and bin combined",
			input:    "Simply add 42 (hex) and 10 (bin) and you will see the result is 68.",
			expected: "Simply add 66 and 2 and you will see the result is 68.",
		},
	}

	passed := 0
	failed := 0
	for _, tc := range tests {
		got := process(tc.input)
		if got == tc.expected {
			fmt.Println("✅ PASS:", tc.name)
			passed++
		} else {
			fmt.Println("❌ FAIL:", tc.name)
			fmt.Println("   input:   ", tc.input)
			fmt.Println("   got:     ", got)
			fmt.Println("   expected:", tc.expected)
			failed++
		}
	}
	fmt.Printf("\n%d passed, %d failed\n", passed, failed)
}
