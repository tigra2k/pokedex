package main

import "fmt"

func commandHelp(args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	for k, v := range command_map {
		fmt.Printf("%s: %s\n", k, v.description)
	}
	return nil
}
