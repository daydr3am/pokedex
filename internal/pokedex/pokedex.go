package pokedex

import (
	"fmt"
	"math/rand"

	"codeberg.org/jadnb/pokedex/internal/pokeapi"
)

type Pokedex struct {
	entries map[string]*pokeapi.Pokemon
}

func NewPokedex() *Pokedex {
	return &Pokedex{
		entries: make(map[string]*pokeapi.Pokemon),
	}
}

func (pokedex *Pokedex) Catch(pokemon *pokeapi.Pokemon) bool {
	randomNumber := rand.Intn(pokemon.BaseExperience)

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	if randomNumber > 40 {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return false
	} else {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		pokedex.entries[pokemon.Name] = pokemon
		return true
	}
}

func (pokedex *Pokedex) Inspect(name string) {
	if val, ok := pokedex.entries[name]; ok {
		fmt.Println("Name:", val.Name)
		fmt.Println("Height:", val.Height)
		fmt.Println("Weight:", val.Weight)
		fmt.Println("Stats:")
		for _, stat := range val.Stats {
			fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types:")
		for _, typ := range val.Types {
			fmt.Printf("  -%s\n", typ.Type.Name)
		}
	} else {
		fmt.Println("you have not caught that pokemon")
	}
}

func (pokedex *Pokedex) CaughtPokemon() {
	fmt.Println("Your Pokedex:")
	for key := range pokedex.entries {
		fmt.Println("  -", key)
	}
}
