package main

import (
	"cursus/cursus"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: go run . <fichier_entrée> <fichier_sortie>")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erreur lecture : %v\n", err)
		os.Exit(1)
	}

	text := string(data)
	text = cursus.HexToDecimal(text)
	text = cursus.BinToDecimal(text)
	text = cursus.ToUpperCase(text)
	text = cursus.ToLowerCase(text)
	text = cursus.ToCapitalize(text)
	text = cursus.FixPunctuation(text)
	text = cursus.FixQuotes(text)
	text = cursus.FixArticles(text)

	err = os.WriteFile(os.Args[2], []byte(text), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erreur écriture : %v\n", err)
		os.Exit(1)
	}

	fmt.Println(text)
}
