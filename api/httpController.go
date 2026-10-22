package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func NewClient(timeout time.Duration, cache *Cache) *Client {
	return &Client{
		httpClient: http.Client{Timeout: timeout},
		cache:      cache,
	}
}

const LocationAreaURL = "https://pokeapi.co/api/v2/location-area/"

const PokemonURL = "https://pokeapi.co/api/v2/pokemon/"

func checkAndGetCache[T any](url string, c *Client, responseVar *T) (bool, error) {
	cacheItem, isCached := c.cache.get(url)
	if isCached {
		err := json.Unmarshal(cacheItem, responseVar)
		if err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}

func fetchJSON[T any](url string, c *Client, responseVar *T) error {
	res, err := c.httpClient.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		return fmt.Errorf("unexpected HTTP status: %d", res.StatusCode)
	}
	bodyBytes, readErr := io.ReadAll(res.Body)
	if readErr != nil {
		return readErr
	}

	if decodeErr := json.Unmarshal(bodyBytes, responseVar); decodeErr != nil {
		return decodeErr
	}
	c.cache.add(url, bodyBytes)
	return nil
}

func (c *Client) GetLocationAreas(url *string) (LocationAreaResponse, error) {
	urlReq := LocationAreaURL
	if url != nil {
		urlReq = *url
	}
	var locationAreaResponse LocationAreaResponse
	hasCache, cacheErr := checkAndGetCache[LocationAreaResponse](urlReq, c, &locationAreaResponse)
	if cacheErr != nil {
		return LocationAreaResponse{}, cacheErr
	}
	if hasCache {
		return locationAreaResponse, nil
	}
	err := fetchJSON[LocationAreaResponse](urlReq, c, &locationAreaResponse)
	if err != nil {
		return LocationAreaResponse{}, err
	}
	return locationAreaResponse, nil
}

func (c *Client) GetLocationAreaPokemons(locationArea string) (OneLocationAreaResponse, error) {
	urlReq := LocationAreaURL + locationArea
	var oneLocationArea OneLocationAreaResponse
	hasCache, cacheErr := checkAndGetCache[OneLocationAreaResponse](urlReq, c, &oneLocationArea)
	if cacheErr != nil {
		return OneLocationAreaResponse{}, cacheErr
	}
	if hasCache {
		return oneLocationArea, nil
	}
	err := fetchJSON[OneLocationAreaResponse](urlReq, c, &oneLocationArea)
	if err != nil {
		return OneLocationAreaResponse{}, err
	}
	return oneLocationArea, nil
}

func (c *Client) GetAPokemon(pokemonName string) (Pokemon, error) {
	urlReq := PokemonURL + pokemonName + "/"
	var pokemon Pokemon
	hasCache, cacheErr := checkAndGetCache[Pokemon](urlReq, c, &pokemon)
	if cacheErr != nil {
		return Pokemon{}, cacheErr
	}
	if hasCache {
		return pokemon, nil
	}
	err := fetchJSON[Pokemon](urlReq, c, &pokemon)
	if err != nil {
		return Pokemon{}, err
	}
	return pokemon, nil
}
