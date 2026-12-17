package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"pokedex/internal/pokecache"
)

func TestGetLocationsUsesCache(t *testing.T) {
	var requests atomic.Int32

	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)

			w.Header().Set("Content-Type", "application/json")

			fmt.Fprint(w, `{
				"count": 1,
				"next": null,
				"previous": null,
				"results": [
					{
						"name": "forest-area",
						"url": "https://example.com/1"
					}
				]
			}`)
		}),
	)

	defer server.Close()

	cache := pokecache.NewCache(time.Minute)

	for i := 0; i < 2; i++ {
		data, err := getLocations(server.URL, cache)

		if err != nil {
			t.Fatal(err)
		}

		if len(data.Results) != 1 {
			t.Fatalf("Expected 1 location, got %d", len(data.Results))
		}

		if data.Results[0].Name != "forest-area" {
			t.Error("Unexpected location name")
		}
	}

	if requests.Load() != 1 {
		t.Errorf("Expected 1 HTTP request, got %d", requests.Load())
	}
}
func TestGetLocationsHTTPError(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}),
	)

	defer server.Close()

	cache := pokecache.NewCache(time.Minute)

	_, err := getLocations(server.URL, cache)

	if err == nil {
		t.Fatal("Expected HTTP error")
	}

	_, found := cache.Get(server.URL)

	if found {
		t.Error("Failed HTTP response should not be cached")
	}
}

func TestGetLocationsInvalidJSON(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			fmt.Fprint(w, "invalid json")
		}),
	)

	defer server.Close()

	cache := pokecache.NewCache(time.Minute)

	_, err := getLocations(server.URL, cache)

	if err == nil {
		t.Fatal("Expected JSON decoding error")
	}

	_, found := cache.Get(server.URL)

	if found {
		t.Error("Invalid JSON should not be cached")
	}
}
