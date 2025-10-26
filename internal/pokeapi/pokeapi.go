package pokeapi

import (
	"fmt"
	"net/http"
	"io"
	"encoding/json"
	"strconv"
	"regexp"
)

type Cfg struct {
	Next string
	Prev string
	Cache *Cache
	Pokedex map[string]Pokemon
	LastCatch string
	Luck int
}

type Locations struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`

	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type Encounters struct {

	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`

	Name  string `json:"name"`

	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	BaseExperience         int    `json:"base_experience"`
	Height                 int    `json:"height"`
	ID                     int    `json:"id"`
	LocationAreaEncounters string `json:"location_area_encounters"`
	Name                   string `json:"name"`

	Species   struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"species"`

	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`

	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`

	Weight int `json:"weight"`
}

var Cols = map[string]int {
	"white": 255,
	"red": 88,
	"green": 47, 
	"grey": 240, 

    "normal": 244, // gray
    "fire": 196, // bright red
    "water": 27,  // deep blue
    "electric": 226, // bright yellow
    "grass": 34,  // green
    "ice": 123, // light cyan
    "fighting": 160, // dark red
    "poison": 129, // purple
    "ground": 130, // brownish
    "flying": 117, // light blue
    "psychic": 201, // pink/magenta
    "bug": 64,  // olive green
    "rock": 137, // tan
    "ghost": 99,  // indigo
    "dragon": 93,  // violet
    "dark": 240, // dark gray
    "steel": 250, // silver/gray
    "fairy": 219, // light pink
	"off": 15,
    }



func LocationsGet(url string, cfg *Cfg) ([]byte, error) {

	entry, exists := cfg.Cache.Get(url)

	if exists {

		locs := Locations{}
		err := json.Unmarshal(entry, &locs)
		if err != nil { return []byte{}, fmt.Errorf("Could not parse json data: %w\n", err)}


		cfg.Next, cfg.Prev = locs.Next, locs.Previous
		data := make([]byte, 4096)

		for _, result := range locs.Results {
			regex := regexp.MustCompile(`location-area\/(\d+)`)
			loc := regex.FindStringSubmatch(result.URL)[1]
			num, err := strconv.Atoi(loc)
			if err != nil { fmt.Printf("Fix you're codeing: %v", err) }

			str := fmt.Sprintf("%3d: %s", num, result.Name)
			data = append(data, (str + "\n")...)
		}
		return data, nil

	}


	res, err := http.Get(url)
	if err != nil {
		return []byte{},
		fmt.Errorf("Get request failed, statuscode %v: - %w\n", res.StatusCode, err)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil { return []byte{}, fmt.Errorf("Error reading body: %w\n", err)}

	cfg.Cache.Add(url, body)

	locs := Locations{}
	err = json.Unmarshal(body, &locs)
	if err != nil { return []byte{}, fmt.Errorf("Could not parse json data: %w\n", err)}


	cfg.Next, cfg.Prev = locs.Next, locs.Previous
	data := make([]byte, 4096)

	for _, result := range locs.Results {
		
		regex := regexp.MustCompile(`location-area\/(\d+)`)
		loc := regex.FindStringSubmatch(result.URL)[1]
		num, err := strconv.Atoi(loc)
		if err != nil { fmt.Printf("Fix you're codeing: %v", err) }
		
		str := fmt.Sprintf("%3d: %s", num, result.Name)
		data = append(data, (str + "\n")...)
	}


	return data, nil	
}


func EncountersGet(url string, cfg *Cfg) (string, []byte, error) {

	entryC, exists := cfg.Cache.Get(url)
	if exists {

		encs := Encounters{}
		err := json.Unmarshal(entryC, &encs)
		if err != nil { return "", []byte{}, fmt.Errorf("Could not parse json data: %w\n", err)}

		data := make([]byte, 512)
		pdx := cfg.Pokedex

		for _, enc := range encs.PokemonEncounters {
			col := "white"
			entry, exists := pdx[enc.Pokemon.Name]
			if exists {
				col = entry.Types[0].Type.Name
			}

			name := fmt.Sprintf("\033[38;5;%dm%s\033[0m",
				Cols[col],
				enc.Pokemon.Name)
			data = append(data, (" - " + name + "\n")...)
		}
		return encs.Location.Name, data, nil
	}


	res, err := http.Get(url)
	if err != nil {
		return "", []byte{},
		fmt.Errorf("Get request failed, statuscode %v: - %w\n", res.StatusCode, err)
	}
	if res.StatusCode == 404 {
		fmt.Printf(" 404 Not Found :(")
		return "", []byte{}, nil 
	}
 

	body, err := io.ReadAll(res.Body)
	if err != nil { return "", []byte{}, fmt.Errorf("Error reading body: %w\n", err)}

	cfg.Cache.Add(url, body)

	encs := Encounters{}
	err = json.Unmarshal(body, &encs)
	if err != nil { return "", []byte{}, fmt.Errorf("Could not parse json data: %w\n", err)}




	data := make([]byte, 512)
	pdx := cfg.Pokedex
	for _, enc := range encs.PokemonEncounters {

		col := "white"
		entry, exists := pdx[enc.Pokemon.Name]
		if exists {
			col = entry.Types[0].Type.Name
		}

        name := fmt.Sprintf("\033[38;5;%dm%s\033[0m",
			Cols[col],
			enc.Pokemon.Name)
		data = append(data, (" - " + name + "\n")...)
	}

	return encs.Location.Name, data, nil
}


func PokemonGet(url string, cfg *Cfg) (Pokemon, error) {

	entryC, exists := cfg.Cache.Get(url)
	if exists {

		pokemon := Pokemon{}
		err := json.Unmarshal(entryC, &pokemon)
		if err != nil { return Pokemon{}, fmt.Errorf("Could not parse json data: %w\n", err)}

		// TODO: 
		//fmt.Printf("\t%s, \n\tbase exp: %d\n", pokemon.Name, pokemon.BaseExperience)

		return pokemon, nil
	}


	res, err := http.Get(url)
	if err != nil {
		return Pokemon{},
		fmt.Errorf("Get request failed, statuscode %v: - %w\n", res.StatusCode, err)
	}

	if res.StatusCode == 404 {
		fmt.Printf(" 404 Not Found :(\n")
		return Pokemon{}, nil 
	}
 
	body, err := io.ReadAll(res.Body)
	if err != nil { return Pokemon{}, fmt.Errorf("Error reading body: %w\n", err)}

	cfg.Cache.Add(url, body)

	pokemon := Pokemon{}
	err = json.Unmarshal(body, &pokemon)
	if err != nil { return Pokemon{}, fmt.Errorf("Could not parse json data: %w\n", err)}

	return pokemon, nil
}


