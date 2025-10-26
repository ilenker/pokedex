package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	papi "github.com/ilenker/pokedex/internal/pokeapi"
	"golang.org/x/term"
)

const (
	locURL = "https://pokeapi.co/api/v2/location-area/"
	pokURL = "https://pokeapi.co/api/v2/pokemon/"
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *papi.Cfg, arg string) error
}

var fd int
var usage string
var commands = map[string]cliCommand {
	"exit": {
		name:        "exit",
		description: "Exits the Pokedex",
		callback:     commandExit,
	},
	"quit": { name: "", description: "exit alias", callback: commandExit, },

	"help": {
		name:        "help",
		description: "Display the help",
		callback:     commandHelp,
	},
	"hlp": { name: "", description: "help alias ", callback: commandHelp, },
	"h": { name: "", description: "help alias ", callback: commandHelp, },

	"map": {
		name:        "map",
		description: "Page forward through locations",
		callback:     commandMap,
	},
	"mapb": {
		name:        "mapb",
		description: "Page backward through locations",
		callback:     commandMapb,
	},

	"explore": {
		name:        "explore",
		description: "Get all Pokemon in given area\n\t\tExample:   explore hoenn-route-126-underwater\n\t\tor use ID: explore 420\n\t",
		callback:     commandExplore,
	},
	"dora": { name: "", description: "explore alias", callback: commandExplore, },

	"catch": {
		name:        "catch",
		description: "Throw Pokeball and try to catch em all!!1!",
		callback:     commandCatch,
	},
	"ball": { name: "", description: "catch alias", callback: commandCatch, },

	"inspect": {
		name:        "inspect",
		description: "View info of caught Pokemon. inspect <name>.\n\t\t(omit name for last catch)",
		callback:     commandInspect,
	},
	"stat": { name: "", description: "inspect alias", callback: commandInspect, },
	"insp": { name: "", description: "inspect alias", callback: commandInspect, },
	"view": { name: "", description: "inspect alias", callback: commandInspect, },

	"pokedex": {
		name:        "pokedex",
		description: "View your Pokemon collection",
		callback:     commandPokedex,
	},
	"pdx": { name: "", description: "pokedex alias", callback: commandPokedex, },
}


func main() {
	fd = int(os.Stdin.Fd())

	fmt.Printf("      Welcome to the Pokedex!\n")
	for key, val := range icons {
		fmt.Printf("%s ", CTxt(string(val), key))
	}
	fmt.Printf("\nPokedex > ")

	for _, val := range commands {
		if val.name != "" {
			usage += fmt.Sprintf("%-10s%s\n", val.name + ":", val.description)
		}
	}

	cache := papi.NewCache(15 * time.Second)
	pokedex := make(map[string]papi.Pokemon)

	cfg := papi.Cfg{
		Next: "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20",
		Prev: "",
		Cache: cache,
		Pokedex: pokedex,
		LastCatch: "",
		Luck: 50,
	}

	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		input := cleanInput(scanner.Text())
		if len(input) == 0 { continue }
		if commands[input[0]].description == "" {
			fmt.Printf("Unknown command\n")
		} 

		callback := commands[input[0]].callback

		arg := ""
		if len(input) > 1 {
			arg = input[1]
		} 

		if callback != nil {
			err := callback(&cfg, arg)
			if err != nil {
				fmt.Printf("Error on callback: %v", err)
			}
		}
		fmt.Printf("Pokedex > ")
	}
}


func cleanInput(text string) []string {
	output := strings.Fields(text)

	for i, word := range output {
		output[i] = strings.TrimSpace(strings.ToLower(word))
	}

	return output
}


func commandExit(cfg *papi.Cfg, arg string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}


func commandHelp(cfg *papi.Cfg, arg string) error {
	fmt.Printf("Usage:\n\n")
	fmt.Printf("%s", usage)
	return nil
}


func commandMap(cfg *papi.Cfg, arg string) error {
	locs, err := papi.LocationsGet(cfg.Next, cfg)

	if err != nil { return err}

	fmt.Println(CTxt("page fwrd/back: map/mapb | explore <name-or-id>", "grey"))

	fmt.Println()
	fmt.Println(string(locs))
	fmt.Println()

	return nil
}


func commandMapb(cfg *papi.Cfg, arg string) error {
	if cfg.Prev == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	locs, err := papi.LocationsGet(cfg.Prev, cfg)

	if err != nil { return err}

	fmt.Println(CTxt("page fwrd/back: map/mapb | explore <name-or-id>", "grey"))

	fmt.Println()
	fmt.Println(string(locs))
	fmt.Println()

	return nil
}


func commandExplore(cfg *papi.Cfg, arg string) error {
	if arg == "" {
		fmt.Println("Usage: explore <area-name>, or explore <area-id>")
		return nil
	}

	loc, encs, err := papi.EncountersGet(locURL + arg, cfg)
	if err != nil { return err }

	fmt.Printf(C("grey") + "Exploring %s", loc)
	pause := time.Duration(80)
	time.Sleep(pause * time.Millisecond); fmt.Printf("."); 
	time.Sleep(pause * time.Millisecond); fmt.Printf("."); 
	time.Sleep(pause * time.Millisecond); fmt.Printf(".\n"); 

	fmt.Println(C("off"))
	fmt.Println(string(encs))

	return nil
}


func commandCatch(cfg *papi.Cfg, arg string) error {
	if arg == "" {
		fmt.Println(CTxt("Usage: catch <pokemon-name>, or catch <pokemon-id>", "grey"))
		return nil
	}

	pokemon, err := papi.PokemonGet(pokURL + arg, cfg)
	if err != nil { return err }

	if pokemon.Name == "" {
		return nil
	}

	if pokemon.Name == "sudowoodo" {
		oldState, _ := term.MakeRaw(fd)
			fmt.Printf("[sudo] password for ashketchum: ")
			time.Sleep(3 * time.Second); fmt.Printf(":)")
			time.Sleep(500 * time.Millisecond)
			fmt.Printf("\r\033[2K")
		term.Restore(fd, oldState)
	}


	oldState, _ := term.MakeRaw(fd)
		fmt.Printf(" \U000F041D Throwing a Pokeball at %s", pokemon.Name)
		pause := time.Duration(350 + pokemon.BaseExperience)
		time.Sleep(pause * time.Millisecond); fmt.Printf("."); 
		time.Sleep(pause * time.Millisecond); fmt.Printf("."); 
		time.Sleep(pause * time.Millisecond); fmt.Printf(".\n"); 
	term.Restore(fd, oldState)
	fmt.Printf("\r\033[2K")

	chance := int(100 * iLerp(-50, 608, float64(pokemon.BaseExperience)))

	if roll := cfg.Luck + (rand.Int() % 100) - (rand.Int() % chance); roll > (chance) {

		fmt.Printf(
			" - " +
			CTxt( pokemon.Name, pokemon.Types[0].Type.Name) +
			CTxt(" CAUGHT !", "green") +
			"\t" +
			CTxt("roll(%d/%d)", "grey") +
			"\n",
			roll, chance)

		cfg.Pokedex[pokemon.Name] = pokemon
		cfg.LastCatch = pokemon.Name

	} else {
		fmt.Printf(
			" - " +
			CTxt(pokemon.Name, pokemon.Types[0].Type.Name) +
			CTxt(" got away...", "red") +
			"\t" +
			CTxt("roll(%d/%d)", "grey") +
			"\n",
			roll, chance)
	}

	fmt.Println()
	return nil
}

func commandInspect(cfg *papi.Cfg, arg string) error {
	if arg == "" && cfg.LastCatch != "" {
		printCard(cfg.Pokedex[cfg.LastCatch])
	}

	entry, exists := cfg.Pokedex[arg]
	if exists {
		printCard(entry)
		return nil
	} 
	return nil
}


func commandPokedex(cfg *papi.Cfg, arg string) error {
	for _, val := range cfg.Pokedex {
		fmt.Printf(" - %s\n", CTxt(val.Name, val.Types[0].Type.Name))
	}
	return nil
}

// Inverse lerp
func iLerp(a, b, value float64) float64 {
    if a == b {
        return 0 // avoid divide-by-zero
    }
    return (value - a) / (b - a)
}


func printCard(p papi.Pokemon) {
	name := strings.ToUpper(p.Name[0:1]) + p.Name[1:len(p.Name)]
	hgt  := fmt.Sprintf("%.1fm" , float32(p.Height) / 10)
	wgt  := fmt.Sprintf("%.1fkg", float32(p.Weight) / 10)
	hp   := p.Stats[0].BaseStat
	atk  := fmt.Sprintf("%d/%d", p.Stats[1].BaseStat, p.Stats[3].BaseStat)
	def  := fmt.Sprintf("%d/%d", p.Stats[2].BaseStat, p.Stats[4].BaseStat)
	spd  := p.Stats[5].BaseStat

	types := CTxt(abbr[p.Types[0].Type.Name],
		               p.Types[0].Type.Name) + " "
	ic := CTxt(icons[p.Types[0].Type.Name],
		             p.Types[0].Type.Name)

	if len(p.Types) == 2 {
		types = types + CTxt(abbr[p.Types[1].Type.Name],
			                      p.Types[1].Type.Name) + " "
		ic = ic + CTxt(icons[p.Types[1].Type.Name],
			                 p.Types[1].Type.Name)
	}

	// Card formatting
	fmt.Printf("  ╭%s%s╮\n", BTxt(name), strings.Repeat("─", 16 - len(p.Name )))
	fmt.Printf("  │%s%s%s│\n", types, strings.Repeat(" ", 16 - (len(p.Types) * 4) - (len(p.Types))), ic)
	//fmt.Printf("  │%s%s│\n", types, strings.Repeat(" ", 16 - (len(p.Types) * 4)))
	fmt.Printf("  │      ----      │\n")              
	fmt.Printf("  │hgt.%12s│\n"  , hgt)
	fmt.Printf("  │wgt.%12s│\n"  , wgt)
	fmt.Printf("  │      ----      │\n")
	fmt.Printf("  │hp%14d│\n"    , hp )
	fmt.Printf("  │atk/sp%10s│\n", atk)
	fmt.Printf("  │def/sp%10s│\n", def)
	fmt.Printf("  │speed%11d│\n" , spd)
	fmt.Printf("  ╰────────────────╯\n")

}

var abbr = map[string]string {
    "normal"  : "NRM", 
    "fire"    : "FIR", 
    "water"   : "WTR",  
    "electric": "ELC", 
    "grass"   : "GRS",  
    "ice"     : "ICE", 
    "fighting": "FGT", 
    "poison"  : "PSN", 
    "ground"  : "GRD", 
    "flying"  : "FLY", 
    "psychic" : "PSY", 
    "bug"     : "BUG",  
    "rock"    : "RCK", 
    "ghost"   : "GHT",  
    "dragon"  : "DRG",  
    "dark"    : "DRK", 
    "steel"   : "STL", 
    "fairy"   : "FAY", 
    }

var icons = map[string]string {
    "normal"  : "\uf1db"      ,
    "fire"    : "\uf06d"      ,
    "water"   : "\U000F058C\b",  
    "electric": "\U000F140B\b", 
    "grass"   : "\U000F1510\b",  
    "ice"     : "\uf2dc"      ,
    "fighting": "\ueefd"      ,
    "poison"  : "\ue231"      ,
    "ground"  : "\U000F15FE\b", 
    "flying"  : "\U000F06D3\b", 
    "psychic" : "\uf06e"      ,
    "bug"     : "\uf188"      , 
    "rock"    : "\ue2a6"      ,
    "ghost"   : "\U000F02A0\b",  
    "dragon"  : "\ueef8"      ,
    "dark"    : "\ue3cb"      ,
    "steel"   : "\U000F06F8\b", 
    "fairy"   : "\U000F0AE3\b", 
    }

// Color ANSI escape sequence for string only
// CTxt("color this text", "red") -> red text 
func CTxt(text string, col string) string {
    return fmt.Sprintf("\033[38;5;%dm%s\033[0m", papi.Cols[col], text)
}

// Bold ANSI escape sequence
// BTxt("bolded") -> **bolded**
func BTxt(text string) string {
    return fmt.Sprintf("\033[1m%s\033[22m", text)
}

// Color ANSI escape sequence on until turned off via C("off")
// C("red") -> red activated until C("off") is called
func C(col string) string {
	if col == "off" {
		return "\033[0m"
	}
    return fmt.Sprintf("\033[38;5;%dm", papi.Cols[col])
}

