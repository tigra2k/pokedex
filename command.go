package main

func getCommand(name string) interface{} {
	switch name {
	case "exit":
		return commandExit
	case "help":
		return commandHelp
	case "map":
		return commandMap
	case "mapb":
		return commandMapb
	default:
		return nil
	}
}
