package main
import ("fmt"
		"strings"
		"os"
		"bufio"
		"pokedex/internal/pokeapi"
		"time"
)

type cliCommand struct {
	name string
	description string
	callback func(*config, ...string) error
}

type config struct {
	pokeapiClient	pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	pokedexCaught	map[string]pokeapi.Pokemon
}

func loadCommands() map[string]cliCommand {
	commandMap := map[string]cliCommand{
		"exit": {
			name:			"exit",
			description: 	"Exit the Pokedex",
			callback:		commandExit,
		},

		"map": {
			name:			"map",
			description:	"Map next locations",
			callback:		commandMapf,
		},

		"mapb": {
			name:			"mapb",
			description:	"Map next locations",
			callback:		commandMapb,
		},

		"explore": {
			name:		"explore",
			description: "Explore a location area",
			callback:	commandExplore,
		},

		"catch": {
			name:		"catch",
			description: "Attempts to catch a Pokemon",
			callback:	commandCatch,
		},

		"inspect": {
			name:		"inspect",
			description: "Prints data about Pokemon (if caught)",
			callback:	commandInspect,
		},

		"pokedex": {
			name:		"pokedex",
			description: "Lists all caught Pokemon",
			callback: 	commandPokedex,
		},

	}
	return commandMap
}


func commandExit(cfg *config, args ...string) error {
	fmt.Printf("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil
}




func cleanInput(innyput string) []string {
	innyput = strings.TrimSpace(innyput)
	innyput = strings.ToLower(innyput)
	res := strings.Fields(innyput)
	return res
}




func main() {
	
	scanner := bufio.NewScanner(os.Stdin)
	pokeClient := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		pokeapiClient: pokeClient,
		pokedexCaught: make(map[string]pokeapi.Pokemon),
	}

	commandMap := loadCommands()

	commandHelp := func(cfg *config, args ...string) error {
		fmt.Println("Welcome to the Pokedex!\nUsage:")
		for _, key := range commandMap {
			fmt.Printf("%s: %s\n", key.name, key.description)
		}
		return nil
	}

	commandMap["help"] = cliCommand{
			name: 			"help",
			description:	"Displays a help message",
			callback:		commandHelp,
		}

	for {
		fmt.Print("Pokedex > ")

		scanner.Scan()
		text := scanner.Text()
		if len(text) == 0 {
		continue
	}
	words := cleanInput(text)
	
	cmd, ok := commandMap[words[0]]
	if ok {
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}
		err := cmd.callback(cfg, args...)
		if err !=nil {
			fmt.Println(err)
		}
	}else{
		fmt.Printf("Command '%s' not found\n", words[0])
	}

}
}
