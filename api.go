package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"pokedex/internal/pokecache"
)

func getLocations(
	url string,
	cache *pokecache.Cache,
) (LocationsResponse, error) {

	var data LocationsResponse

	err := fetchJSON(url, cache, &data)

	if err != nil {
		return LocationsResponse{}, err
	}

	return data, nil
}

func fetchJSON(
	url string,
	cache *pokecache.Cache,
	destination any,
) error {

	body, found := cache.Get(url)

	if !found {
		fmt.Println("Cache Miss")

		response, err := http.Get(url)

		if err != nil {
			return err
		}

		defer response.Body.Close()

		if response.StatusCode != http.StatusOK {
			return fmt.Errorf(
				"unexpected status code: %d",
				response.StatusCode,
			)
		}

		body, err = io.ReadAll(response.Body)

		if err != nil {
			return err
		}

	} else {
		fmt.Println("Cache Hit")
	}

	err := json.Unmarshal(body, destination)

	if err != nil {
		return err
	}

	if !found {
		cache.Add(url, body)
	}

	return nil
}

func getLocationArea(
	url string,
	cache *pokecache.Cache,
) (LocationAreaResponse, error) {

	var data LocationAreaResponse

	err := fetchJSON(url, cache, &data)

	if err != nil {
		return LocationAreaResponse{}, err
	}

	return data, nil
}
func getPokemon(
	url string,
	cache *pokecache.Cache,
) (Pokemon, error) {
	var data Pokemon

	err := fetchJSON(url, cache, &data)

	if err != nil {
		return Pokemon{}, err
	}

	return data, nil
}
