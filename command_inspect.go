package main

import (
	"errors"
	"fmt"
)

func commandInspect(args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide the name of the Pokemon")
	}
	pokemonName := args[0]
	pokemon, exists := store_pokemon[pokemonName]
	if !exists {
		fmt.Println(pokemonName, " do you not caching ")
		return nil
	}
	fmt.Println("Name:", pokemon.Name)
	fmt.Println("Height:", pokemon.Height)
	fmt.Println("Weight:", pokemon.Weight)
	fmt.Println("Stats:")
	for _, v := range pokemon.Stats {
		fmt.Printf(" -%s: %d\n", v.Stat.Name, v.BaseStart)
	}
	fmt.Println("Types:")
	for _, v := range pokemon.Types {
		fmt.Println(" -", v.Type.Name)
	}
	return nil
}
