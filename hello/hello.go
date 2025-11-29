package main

import (
	"fmt"
)

type Language int

const (
	En Language = iota // 0
	Fr                 // 1
	Sp                 // 2
)

var prefixDictionary = map[Language]string{
	En: "Hello, ",
	Sp:	 "Hola, ",
	Fr: "Bonjour, ",
}

func Hello(name string, language Language) string {
	if name == "" {
		name = "World"
	}
	prefix, exists := prefixDictionary[language]

	if !exists {
		prefix = prefixDictionary[En]
	}

	return prefix + name
}

func main() {
	fmt.Println(Hello("World", En))
}
