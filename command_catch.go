package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
)

type (
	PokemonStat struct {
		BaseStart int `json:"base_stat"`
		Effort    int `json:"effort"`
		Stat      struct {
			Name string `json:"name"`
		} `json:"stat"`
	}
	PokemonType struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	}
)

type PokemonTypes struct {
	Slot   int         `json:"slot"`
	Effort int         `json:"effort"`
	Type   PokemonType `json:"type"`
}
type Pokemon struct {
	ID             int            `json:"id"`
	Name           string         `json:"name"`
	BaseExperience int            `json:"base_experience"`
	Height         int            `json:"height"`
	Weight         int            `json:"weight"`
	Stats          []PokemonStat  `json:"stats"`
	Types          []PokemonTypes `json:"types"`
}

var store_pokemon map[string]Pokemon = make(map[string]Pokemon)

func catch(args ...string) error {
	end_point := "pokemon/"
	var pokemonName string
	if len(args) != 1 {
		return errors.New("not found Pokemon name")
	} else {
		pokemonName = args[0]
	}
	var pokemon Pokemon
	response, err := http.Get(poke_api_url + end_point + pokemonName)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(response.Body)
	if err := decoder.Decode(&pokemon); err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	if chance(pokemon.BaseExperience) {
		store_pokemon[pokemon.Name] = pokemon
		fmt.Println(pokemon.Name, "was caught!")
	} else {
		fmt.Println(pokemon.Name, "escaped!")
	}

	return nil
}

func showStore(args ...string) error {
	fmt.Println("Your Pokedex:")
	for k := range store_pokemon {
		fmt.Printf(" - %s\n", k)
	}
	return nil
}

func chance(index int) bool {
	r := rand.Intn(1000)
	return r > index
}
