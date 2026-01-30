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

const locationBaseUrl = "https://pokeapi.co/api/v2/location-area/"

func NewPokeClient() *PokeApiClient {
	return &PokeApiClient{
		nextLocationUrl: locationBaseUrl,
		cache:           pokecache.NewCache(5 * time.Minute),
	}
}

func (self *PokeApiClient) get(url string) ([]byte, error) {
	if data, ok := self.cache.Get(url); ok {
		return data, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		return nil, err
	}

	self.cache.Add(url, body)

	return body, nil
}

func (self *PokeApiClient) fetchLocationList(url string) (*LocationAreaListResponse, error) {
	body, err := self.get(url)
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

func (this *PokeApiClient) NextLocations() (*LocationAreaListResponse, error) {
	if this.nextLocationUrl == "" {
		return nil, fmt.Errorf("You are on the last page")
	}

	response, err := this.fetchLocationList(this.nextLocationUrl)
	if err != nil {
		return nil, err
	}

	this.nextLocationUrl = response.Next
	this.previousLocationUrl = response.Previous
	return response, nil
}

func (this *PokeApiClient) PreviousLocations() (*LocationAreaListResponse, error) {
	if this.previousLocationUrl == "" {
		return nil, fmt.Errorf("You are on the first page")
	}

	response, err := this.fetchLocationList(this.previousLocationUrl)
	if err != nil {
		return nil, err
	}

	this.nextLocationUrl = response.Next
	this.previousLocationUrl = response.Previous
	return response, nil
}

func (this *PokeApiClient) GetLocation(name string) (*LocationAreaResponse, error) {
	url := locationBaseUrl + name
	content, err := this.get(url)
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
