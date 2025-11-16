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

func (c *Client) GetPokemonArea(name string) ([]byte, error){

	return nil, nil
}
