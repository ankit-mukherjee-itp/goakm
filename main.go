package main

import (
	"fmt"
)

type englishBot struct {
	speech string
}

type spanishBot struct {
	speech string
}

func (eb englishBot) translate() string {
	if eb.speech == "Hola" {
		return "Hello"
	}
	return "f off"
}

func (sb spanishBot) translate() string {
	if sb.speech == "Hello" {
		return "Hola"
	}
	return "chupa mi poya"
}

func main() {

	eng := englishBot{
		speech: "Hola",
	}

	spn := spanishBot{
		speech: "Hello",
	}

	fmt.Println(eng.translate())
	fmt.Println(spn.translate())
}
