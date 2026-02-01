package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"codeberg.org/jadnb/pokedex/internal/pokecache"
)

type ListResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
}

type NamedAPIResource struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type Name struct {
	Name     string           `json:"name"`
	Language NamedAPIResource `json:"language"`
}

type Encounter struct {
	MinLevel        int                `json:"min_level"`
	MaxLevel        int                `json:"max_level"`
	ConditionValues []NamedAPIResource `json:"condition_values"`
	Chance          int                `json:"chance"`
	Method          NamedAPIResource   `json:"method"`
}

type VersionEncounterDetail struct {
	Version          NamedAPIResource `json:"version"`
	MaxChance        int              `json:"max_chance"`
	EncounterDetails []Encounter      `json:"encounter_details"`
}

type PokemonEncounter struct {
	Pokemon        NamedAPIResource         `json:"pokemon"`
	VersionDetails []VersionEncounterDetail `json:"version_details"`
}

type LocationAreaListResponse struct {
	ListResponse
	Results []NamedAPIResource `json:"results"`
}

type LocationAreaResponse struct {
	Id                int                `json:"id"`
	Name              string             `json:"name"`
	GameIndex         int                `json:"game_index"`
	Location          NamedAPIResource   `json:"location"`
	Names             []Name             `json:"names"`
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokeApiClient struct {
	nextLocationUrl     string
	previousLocationUrl string
	cache               *pokecache.Cache
}

type PokemonAbility struct {
	IsHidden bool             `json:"is_hidden"`
	Slot     int              `json:"slot"`
	Ability  NamedAPIResource `json:"ability"`
}

type PokemonType struct {
	Slot int              `json:"slot"`
	Type NamedAPIResource `json:"type"`
}

type Pokemon struct {
	Id             int                `json:"id"`
	Name           string             `json:"name"`
	BaseExperience int                `json:"base_experience"`
	Height         int                `json:"height"`
	IsDefault      bool               `json:"is_default"`
	Order          int                `json:"order"`
	Weight         int                `json:"weight"`
	Abilities      []PokemonAbility   `json:"abilities"`
	Forms          []NamedAPIResource `json:"forms"`
	GameIndices    []struct {
		GameIndex int              `json:"game_index"`
		Version   NamedAPIResource `json:"version"`
	} `json:"game_indices"`
	HeldItems []struct {
		Item           NamedAPIResource `json:"version"`
		VersionDetails []struct {
			Version NamedAPIResource `json:"version"`
			Rarity  int              `json:"rarity"`
		} `json:"version_details"`
	} `json:"held_items"`
	LocationAreaEncounters string `json:"location_area_encounters"`
	Moves                  []struct {
		Move                NamedAPIResource `json:"move"`
		VersionGroupDetails []struct {
			MoveLearnMethod NamedAPIResource `json:"move_learn_method"`
			VersionGroup    NamedAPIResource `json:"version_group"`
			LevelLearnedAt  int              `json:"level_learned_at"`
			Order           int              `json:"order"`
		} `json:"version_group_details"`
	} `json:"moves"`
	PastTypes []struct {
		Generation NamedAPIResource `json:"generation"`
		Types      []PokemonType    `json:"types"`
	} `json:"past_types"`
	PastAbilities []struct {
		Generation NamedAPIResource `json:"generation"`
		Abilities  []PokemonAbility
	} `json:"past_abilities"`
	Sprites struct {
		FrontDefault     string `json:"front_default"`
		FrontShiny       string `json:"front_shiny"`
		FrontFemale      string `json:"front_female"`
		FrontShinyFemale string `json:"front_shiny_female"`
		BackDefault      string `json:"back_default"`
		BackShiny        string `json:"back_shiny"`
		BackFemale       string `json:"back_female"`
		BackShinyFemale  string `json:"back_shiny_female"`
	} `json:"sprites"`
	Cries struct {
		Latest string `json:"latest"`
		Legacy string `json:"legacy"`
	} `json:"cries"`
	Species NamedAPIResource `json:"species"`
	Stats   []struct {
		Stat     NamedAPIResource `json:"stat"`
		Effort   int              `json:"effort"`
		BaseStat int              `json:"base_stat"`
	} `json:"stats"`
	Types []PokemonType `json:"types"`
}

const locationBaseUrl = "https://pokeapi.co/api/v2/location-area/"
const pokemonUrl = "https://pokeapi.co/api/v2/pokemon/"

func NewPokeClient() *PokeApiClient {
	return &PokeApiClient{
		nextLocationUrl: locationBaseUrl,
		cache:           pokecache.NewCache(5 * time.Minute),
	}
}

func (client *PokeApiClient) get(url string) ([]byte, error) {
	if data, ok := client.cache.Get(url); ok {
		return data, nil
	}

	res, err := http.Get(url)
	if res.StatusCode == 404 {
		return nil, fmt.Errorf("%s not found", url)
	}
	if err != nil {
		return nil, err
	}

	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		return nil, err
	}

	client.cache.Add(url, body)

	return body, nil
}

func (client *PokeApiClient) fetchLocationList(url string) (*LocationAreaListResponse, error) {
	body, err := client.get(url)
	if err != nil {
		return nil, err
	}

	response := LocationAreaListResponse{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

func (client *PokeApiClient) NextLocations() (*LocationAreaListResponse, error) {
	if client.nextLocationUrl == "" {
		return nil, fmt.Errorf("You are on the last page")
	}

	response, err := client.fetchLocationList(client.nextLocationUrl)
	if err != nil {
		return nil, err
	}

	client.nextLocationUrl = response.Next
	client.previousLocationUrl = response.Previous
	return response, nil
}

func (client *PokeApiClient) PreviousLocations() (*LocationAreaListResponse, error) {
	if client.previousLocationUrl == "" {
		return nil, fmt.Errorf("You are on the first page")
	}

	response, err := client.fetchLocationList(client.previousLocationUrl)
	if err != nil {
		return nil, err
	}

	client.nextLocationUrl = response.Next
	client.previousLocationUrl = response.Previous
	return response, nil
}

func (client *PokeApiClient) GetLocation(name string) (*LocationAreaResponse, error) {
	url := locationBaseUrl + name
	content, err := client.get(url)
	if err != nil {
		return nil, err
	}

	result := LocationAreaResponse{}
	err = json.Unmarshal(content, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (client *PokeApiClient) GetPokemon(name string) (*Pokemon, error) {
	url := pokemonUrl + name
	content, err := client.get(url)
	if err != nil {
		return nil, err
	}

	result := Pokemon{}
	err = json.Unmarshal(content, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
