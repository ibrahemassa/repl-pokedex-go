package pokeApi

import (
	"encoding/json"
	"io"
	"net/http"
	// "time"
	// "github.com/ibrahemassa/pokedex/internal/pokecache"
)

const URL string = "https://pokeapi.co/api/v2/"

type LocationResult struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Locations struct {
	Next     string           `json:"next"`
	Previous string           `json:"previous"`
	Results  []LocationResult `json:"results"`
}

// type Pokemon struct {
// 	Name string `json:"name"`
// 	Url  string `json:"url"`
// 	Exp int `json:"base_experience"`
// }

type Pokemons struct {
	Encounters []struct {
		Pokemon Pokemon `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func (c *Client) GetLocations(url string) (Locations, error) {
	if url == "" {
		url = URL + "location-area"
	}

	loc := Locations{}

	cacheRes, ok := c.cache.Get(url)
	if ok {
		json.Unmarshal(cacheRes, &loc)
		return loc, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Locations{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Locations{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Locations{}, err
	}

	c.cache.Add(url, body)
	json.Unmarshal(body, &loc)

	return loc, err
}

func (c *Client) GetPokemonArea(name string) ([]byte, error) {
	url := URL + "location-area/" + name

	cacheRes, ok := c.cache.Get(url)
	if ok {
		return cacheRes, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return []byte{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return []byte{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return []byte{}, err
	}

	encs := Pokemons{}
	json.Unmarshal(body, &encs)
	pokemons := []string{}
	for i := range encs.Encounters {
		pokemons = append(pokemons, encs.Encounters[i].Pokemon.Name)
	}

	pokemonsByte, err := json.Marshal(pokemons)
	if err != nil {
		return []byte{}, nil
	}

	c.cache.Add(url, pokemonsByte)

	return pokemonsByte, nil
}

func (c *Client) GetPokemon(name string) (*Pokemon, error){
	url := URL + "pokemon/" + name
	pok := Pokemon{}

	cacheRes, ok := c.cache.Get(url)
	if ok {
		json.Unmarshal(cacheRes, &pok)
		return &pok, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return &Pokemon{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return &Pokemon{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return &Pokemon{}, err
	}

	c.cache.Add(url, body)
	err = json.Unmarshal(body, &pok)

	return &pok, err
}
