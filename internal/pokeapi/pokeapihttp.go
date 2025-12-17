package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/zlaubacher/pokedexcli/internal/pokecache"
)

type Client struct {
	cache      *pokecache.Cache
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

func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		cache: pokecache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) GetLocationAreas(url string) (RespShallowLocations, error) {
	if val, ok := c.cache.Get(url); ok {
		var respLocations RespShallowLocations
		if err := json.Unmarshal(val, &respLocations); err != nil {
			return RespShallowLocations{}, err
		}
		return respLocations, nil
	}

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return RespShallowLocations{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespShallowLocations{}, err
	}

	var respLocations RespShallowLocations
	if err := json.Unmarshal(dat, &respLocations); err != nil {
		return RespShallowLocations{}, err
	}

	c.cache.Add(url, dat)

	return respLocations, nil
}
