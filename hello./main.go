package main

import (
	"flag"
	"fmt"
)

var nFlag = flag.Int("n", 1234, "help message for flag n")

func main() {
	var lang string
	flag.StringVar(&lang,
		"lang",
		"en",
		"The required language, e.g. en, ur....")

	flag.Parse()

	greeting := greet(language(lang))
	fmt.Println(greeting)
}

type language string

var phrasebook = map[language]string{
	"el": "Χαίρετε Κόσμε",
	"en": "Hello world",
	"fr": "Bonjour le monde",
	"he": "עולם שלום",
	"ur": "دنیا ہیلو",
	"vi": "Xin chào ThếGiới",
	"sp": "Hola mundo",
}

func greet(l language) string {
	greeting, ok := phrasebook[l]
	if !ok {
		return fmt.Sprintf("unsupported language: %q", l)
	}
	return greeting
}
