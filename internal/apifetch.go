package internal

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// apiClient is the shared HTTP client with a timeout for fetching data from the external API.
var apiClient = &http.Client{
	Timeout: 15 * time.Second,
}

// fetchJSON sends an HTTP GET request to the specified URL and decodes the JSON response into target.
func fetchJSON(url string, target any) error {
	resp, err := apiClient.Get(url)
	if err != nil {
		return fmt.Errorf("request to %s failed: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code %d from %s", resp.StatusCode, url)
	}

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("failed to decode JSON from %s: %w", url, err)
	}

	return nil
}

// FetchArtists requests and decodes the list of musical artists and bands from the API.
func FetchArtists() ([]Artist, error) {
	url := "https://groupietrackers.herokuapp.com/api/artists"
	var artists []Artist
	if err := fetchJSON(url, &artists); err != nil {
		return nil, err
	}
	return artists, nil
}

// FetchLocations requests and decodes the locations wrapper index from the API.
func FetchLocations() (LocationsIndex, error) {
	url := "https://groupietrackers.herokuapp.com/api/locations"
	var locations LocationsIndex
	if err := fetchJSON(url, &locations); err != nil {
		return LocationsIndex{}, err
	}
	return locations, nil
}

// FetchDates requests and decodes the concert dates wrapper index from the API.
func FetchDates() (DatesIndex, error) {
	url := "https://groupietrackers.herokuapp.com/api/dates"
	var dates DatesIndex
	if err := fetchJSON(url, &dates); err != nil {
		return DatesIndex{}, err
	}
	return dates, nil
}

// FetchRelations requests and decodes the locations-to-dates relation wrapper index from the API.
func FetchRelations() (RelationsIndex, error) {
	url := "https://groupietrackers.herokuapp.com/api/relation"
	var relations RelationsIndex
	if err := fetchJSON(url, &relations); err != nil {
		return RelationsIndex{}, err
	}
	return relations, nil
}
