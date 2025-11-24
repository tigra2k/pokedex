package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type LocationArea struct {
	ID                int                 `json:"id"`
	Name              string              `json:"name"`
	PokemonEncounters []PokemonEncounters `json:"pokemon_encounters"`
}
type PokemonEncounters struct {
	Pokemon PokemonEn `json:"pokemon"`
}
type PokemonEn struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func commandExplore(args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}
	locationName := args[0]
	response, err := http.Get(poke_api_url + "location-area/" + locationName)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	var larea LocationArea

	defer response.Body.Close()

	decoder := json.NewDecoder(response.Body)
	if err := decoder.Decode(&larea); err != nil {
		fmt.Println(err)
		return nil
	}
	fmt.Println("Exploring ", locationName)
	fmt.Println("Found pokemon:")

	for _, poke := range larea.PokemonEncounters {
		fmt.Printf(" - %s\n", poke.Pokemon.Name)
	}
	return nil
}
