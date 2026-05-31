package main

import (
	"fmt"
	"os"
	"io"
	"strings"
	"bufio"
	"time"
	"net/http"
	"encoding/json"
	"math/rand"
	"github.com/isaacrosdail/pokedexcli/internal/pokecache"
)


// Registry of commands
type cliCommand struct {
	name 		string
	description string
	callback 	func(*Config, ...string) error
}

// Map of supported commands:

var commands = map[string]cliCommand{
	"exit": {
		name: "exit",
		description: "Exit the Pokedex",
		callback: commandExit,
	},
	"help": {
		name: "help",
		description: "Displays a help message",
		callback: commandHelp,
	},
	"map": {
		name: "map",
		description: "Displays NEXT set of 20 locations?",
		callback: commandMap,
	},
	"mapb": {
		name: "mapb",
		description: "Displays PREV set of 20 locations?",
		callback: commandMapB,
	},
	"explore": {
		name: "explore",
		description: "Displays PokeMans in given area",
		callback: commandExplore,
	},
	"catch": {
		name: "catch",
		description: "Catch em if you can",
		callback: commandCatch,
	},
	"inspect": {
		name: "inspect",
		description: "Check your haul",
		callback: commandInspect,
	},
	"pokedex": {
		name: "pokedex",
		description: "Which ones have you Ketchumed?",
		callback: commandPokedex,
	},
}

type Config struct {
	Next          string
	Previous      string
	Cache         pokecache.Cache
	caughtPokemon map[string]CaughtPokemon
}

type PokeAPIResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}


var cyanFormat string = "\x1b[36m%s\x1b[0m\n"
var lGreenFormat string = "\x1b[92m%s\x1b[0m\n" // 92m is High-Intensity (Light) Green
var magicFormat string = "\x1b[35m%s\x1b[0m\n" // Surprise Magenta color

// Our in-mem pokedex:
var seen = map[string]struct{}{}
// Pokedex filename:
const POKEDEX_FILENAME string = "pokedex.txt"

// Simple REPL
func main() {
	scanner := bufio.NewScanner(os.Stdin)

	var lines []string
	seen, lines = readInPokedex()
	fmt.Println(lines)

	// Single struct pointer for config obj
	cfg := &Config{
		Next: "https://pokeapi.co/api/v2/location-area",
		Previous: "https://pokeapi.co/api/v2/location-area",
		Cache: pokecache.NewCache(5 * time.Second),
		caughtPokemon: map[string]CaughtPokemon{},
	}

	for ;; {
		fmt.Print("Pokedex >>> ")
		// Get user's input as string
		if scanner.Scan() == true {
			input := scanner.Text()
			cleaned := cleanInput(input)
			//fmt.Printf("Your command was: %v\n", cleaned[0])
			if len(cleaned) == 0 {
				fmt.Println("Error: empty input")
				// "reset loop"?
				continue
			}
			// Feed first arg in as command
			cmd, ok := commands[cleaned[0]]
			if ok {
				args := cleaned[1:]
				err := cmd.callback(cfg, args...) // spread []string as string1, string2, etc.
				if err != nil {
					fmt.Println(err)
				}
			} else {
				fmt.Println("Unknown command")
			}
		}
	}
}

func readInPokedex() (map[string]struct{}, []string) {
	f, err := os.Open(POKEDEX_FILENAME)
	if err != nil {
		return nil, nil
	}
	defer f.Close()

	/// Go has no true 'set', but:
	// seen := map[string]struct{}{}
	/* seen["pikachu"] = struct{}{} // struct{}{} is an empty val - 0 bytes
	_, ok := seen["pikachu"] // ok == true if present
	if ok {
		fmt.Println("already caught it")
	}
	*/

	var lines []string // nil slice, grow as we append
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text()) // take line by line
		seen[scanner.Text()] = struct{}{} // add curr line to "set"
	}
	return seen, lines
}

func savePokedex(seen map[string]struct{}) {
	fmt.Println("current pokedex:", seen)
	f, err := os.Create(POKEDEX_FILENAME)
	if err != nil {
		fmt.Println("oops")
		return
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	for thing := range seen {
		fmt.Println(thing)
		fmt.Fprintln(w, thing)
	}
	w.Flush()  // must flush, else buffered data never hits disk

}

func getPokeResults(cfg *Config, url string) (PokeAPIResponse, error) {
	body, err := fetchWithCache(cfg, url, url)
	if err != nil {
		return PokeAPIResponse{}, err
	}
	data := PokeAPIResponse{}
	if err := json.Unmarshal(body, &data); err != nil {
		return PokeAPIResponse{}, fmt.Errorf("unmarshaling poke results: %w", err)
	}
	cfg.Next, cfg.Previous = data.Next, data.Previous
	return data, nil
}


func commandMap(cfg *Config, opt ...string) error {
	data, err := getPokeResults(cfg, cfg.Next)
	if err != nil {
		return fmt.Errorf("Error from getPokeResults: %v", err)
	}

	for _, val := range data.Results {
		fmt.Println(val.Name)
	}
	return nil
}

func commandMapB(cfg *Config, opt ...string) error {
	if cfg.Previous == "" {
		return fmt.Errorf("PREV is nil")
	}
	data, err := getPokeResults(cfg, cfg.Previous)
	if err != nil {
		return fmt.Errorf("Error from getPokeResults: %v", err)
	}

	for _, val := range data.Results {
		fmt.Println(val.Name)
	}
	return nil
}

func commandExit(cfg *Config, opt ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	savePokedex(seen)
	os.Exit(0)

	return nil
}

func commandHelp(cfg *Config, opt ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Printf("Usage:\n\nhelp: Displays a help message\nexit: Exit the Pokedex\n")

	// iter over commands?
	//for _, cmd := range commands {
	//	fmt.Println("hey")
	//	fmt.Println(cmd)
	//}
	return nil
}

func commandExplore(cfg *Config, opt ...string) error {
	if len(opt) == 0 {
		return fmt.Errorf("commandExplore format: explore [place]")
	}
	// Now .Get() location URL for this place:
	area := opt[0]
	fmt.Printf("Exploring %s...\n", area)

	data, err := getLocationArea(cfg, area)
	if err != nil {
		return fmt.Errorf("commandExplore: err with getLocationArea: %v", err)
	}
	fmt.Println("Found Pokemans:")
	for _, encounter := range data.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func getLocationArea(cfg *Config, name string) (LocationAreaSingleResponse, error) {
	baseURL := "https://pokeapi.co/api/v2/location-area/"
	body, err := fetchWithCache(cfg, name, baseURL+name)
	if err != nil {
		return LocationAreaSingleResponse{}, err
	}
	data := LocationAreaSingleResponse{}
	if err := json.Unmarshal(body, &data); err != nil {
		return LocationAreaSingleResponse{}, fmt.Errorf("unmarshaling location area: %w", err)
	}
	return data, nil
}

func commandCatch(cfg *Config, opt ...string) error {
	if len(opt) == 0 {
		return fmt.Errorf("commandCatch: requires pokeman's name as arg")
	}
	pokemonName := opt[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	// get pokemon info
	baseURL := "https://pokeapi.co/api/v2/pokemon/"
	body, err := fetchWithCache(cfg, pokemonName, baseURL+pokemonName)
	if err != nil {
		return err
	}
	data := CaughtPokemon{}
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	// Try to catch the pokeman
	baseXP := data.BaseExperience
	//baseStat := data.Stats
	catchChance := rand.Float64()
	catchThreshold := 0.7
	fmt.Printf("baseXP: %v, chance: %v\n", baseXP, catchChance)

	// attempt capture
	if catchChance >= catchThreshold {
		fmt.Printf("%s was caught!\n", pokemonName)
		// Store pokemon struct in full in cfg
		cfg.caughtPokemon[data.Name] = data
		// Store in Pokedex
		if _, ok := seen[pokemonName]; !ok {
			seen[pokemonName] = struct{}{} // add to "set"?
		}
		fmt.Printf("Seen is now:")
		for thing := range seen {
			fmt.Println(thing)
		}
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}

func commandInspect(cfg *Config, opt ...string) error {
	if len(opt) == 0 {
		return fmt.Errorf("commandCatch: requires pokeman's name as arg")
	}
	pokemonName := opt[0]
	// Membership check to see if pokemonName is in cfg:
	pokemon, ok := cfg.caughtPokemon[pokemonName]
	if !ok {  // pokemon not caught
		return fmt.Errorf("commandInspect: You haven't caught that Pokeman yet!")
	}
	// print name, height, weight, stats, and type(s) of the Pokemon
	fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\n", strings.ToTitle(pokemonName), pokemon.Height, pokemon.Weight)
	fmt.Println("Stats:")
	for _, val := range pokemon.Stats {
		fmt.Printf(" - %s: %d\n", val.Stat.Name, val.BaseStat)
	}
	fmt.Println("Type(s):")
	for _, val := range pokemon.Types {
		fmt.Printf(" - %s\n", val.Type.Name)
	}

	return nil
}

func commandPokedex(cfg *Config, opt ...string) error {
	// prints list of all names of the pokemans the user has caught
	fmt.Println("Your Pokedex:")
	for _, val := range cfg.caughtPokemon {
		fmt.Printf(" - %s\n", val.Name)
	}
	return nil
}


func fetchWithCache(cfg *Config, cacheKey, url string) ([]byte, error) {
	if body, found := cfg.Cache.Get(cacheKey); found {
		return body, nil
	}
	fmt.Printf(magicFormat, "Name not found in cache :'(")

	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode > 299 {
		return nil, fmt.Errorf("response failed (code %d), body: %s", res.StatusCode, body)
	}
	cfg.Cache.Add(cacheKey, body)
	return body, nil
}

