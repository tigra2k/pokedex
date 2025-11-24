package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/tigra2k/pokedexcli/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(...string) error
}

const (
	poke_api_url = "https://pokeapi.co/api/v2/"
)

var (
	command_map map[string]cliCommand = make(map[string]cliCommand)
	listLocal   listLocation
)
var cache pokecache.Cache = pokecache.NewCache(5 * time.Second)

func clInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}

func main() {
	command_map["exit"] = cliCommand{
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	}
	command_map["help"] = cliCommand{
		name:        "help",
		description: "Displays a help message",
		callback:    commandHelp,
	}
	command_map["map"] = cliCommand{
		name:        "map",
		description: "show locations",
		callback:    commandMap,
	}
	command_map["mapb"] = cliCommand{
		name:        "mapb",
		description: "show previous locations",
		callback:    commandMapb,
	}
	command_map["explore"] = cliCommand{
		name:        "explore",
		description: "Explore location-area",
		callback:    commandExplore,
	}
	command_map["catch"] = cliCommand{
		name:        "catch",
		description: "catch pokemon",
		callback:    catch,
	}
	command_map["pokedex"] = cliCommand{
		name:        "show",
		description: "show catched pokemon",
		callback:    showStore,
	}
	command_map["inspect"] = cliCommand{
		name:        "inspect",
		description: "show data of the catching Pokemon",
		callback:    commandInspect,
	}
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("Pokedex > ")
		scanner.Scan()
		words := clInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		command, exists := command_map[commandName]

		if exists {
			err := command.callback(words[1:]...)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}
