package main

import (
	"fmt"
	"errors"
	"math/rand"
)



func commandMapf(cfg *config, args ...string) error {
	resp, err := cfg.pokeapiClient.ListLocationAreas(cfg.nextLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = resp.Next
	cfg.prevLocationsURL = resp.Previous

	for _, thing := range resp.Results {
		fmt.Printf("Name: %s\n", thing.Name)
	}

	return nil
}


func commandMapb(cfg *config, args ...string) error {
	if cfg.prevLocationsURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	resp, err := cfg.pokeapiClient.ListLocationAreas(cfg.prevLocationsURL)
	if err != nil {
		return err 
	}
	cfg.nextLocationsURL = resp.Next
	cfg.prevLocationsURL = resp.Previous

	for _, thing := range resp.Results {
		fmt.Printf("Name: %s\n", thing.Name)
	}

	return nil
}


func commandExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("Requires one and only one argument")
	}
	res, err := cfg.pokeapiClient.GetLocation(args[0])
	if err != nil {
		return err 
	}

	for _, enc := range res.PokemonEncounters {
		fmt.Println(enc.Pokemon.Name)
	}

	return nil
}


func commandCatch(cfg *config, args ...string) error {
	pokePrey := args[0]
	if _, ok := cfg.pokedexCaught[pokePrey]; ok {
		fmt.Printf("You already have %s!\n", pokePrey)
		return nil
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokePrey)
	url := "https://pokeapi.co/api/v2/pokemon/" + pokePrey + "/"
	res, err := cfg.pokeapiClient.Catch(url)
	if err != nil {
		return err 
	}
	chance_in_range := rand.Intn(res.BaseExperience + 30)
	roll := rand.Intn(30)
	if roll >= chance_in_range {
		fmt.Printf("%s was caught!\n", pokePrey)
		cfg.pokedexCaught[pokePrey] = res
	}else{
		fmt.Printf("%s escaped!\n", pokePrey)
	}

	return nil

}


func commandInspect(cfg *config, args ...string) error {

	if len(args) == 0 {
		fmt.Printf("Not a valid request without a pokemon name!\n")
		return nil
	}

	key := args[0] 
	pokePet, ok := cfg.pokedexCaught[key]
	if !ok {
		fmt.Printf("%s not yet caught!\n", key)
		return nil 
	}

	fmt.Printf("Name: %s\n", pokePet.Name)
	fmt.Printf("Height: %d\n", pokePet.Height)
	fmt.Printf("Weight: %d\n", pokePet.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokePet.Stats {
    	fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range pokePet.Types {
    	fmt.Println("  -", t.Type.Name)
	}

	return nil
}



func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.pokedexCaught) == 0 {
		fmt.Printf("You haven't caught any Pokemon yet!\n")
		return nil 
	}

	for _, pok := range cfg.pokedexCaught {
		fmt.Printf(" - %s\n", pok.Name)
	}

	return nil

}