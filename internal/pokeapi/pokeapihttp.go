package pokeapi

import (
	"encoding/json"
	"net/http"
	"time"
)

type Client struct {
	httpClient http.Client
}

type RespShallowLocations struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func NewClient(timeout time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) GetLocationAreas(url string) (RespShallowLocations, error) {
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return RespShallowLocations{}, err
	}
	defer resp.Body.Close()
	var respLocations RespShallowLocations
	decoder := json.NewDecoder(resp.Body)
	if decErr := decoder.Decode(&respLocations); decErr != nil {
		return RespShallowLocations{}, decErr
	}
	return respLocations, nil
}
