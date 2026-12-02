package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/ethanefung/pokedex/internal/pokecache"
)

type Client struct {
	cache *pokecache.Cache
}

func NewClient(cacheInterval time.Duration) Client {
	return Client{
		cache: pokecache.NewCache(cacheInterval),
	}
}

func (c *Client) Close() {
	c.cache.Close()
}

func (c Client) Get[R any](path string) (R, error) {
	var zero R
	if cached, ok := c.cache.Get(path); ok {
		var result R
		err := json.Unmarshal(cached, &result)
		if err != nil {
			return zero, err
		}
		return result, nil
	}

	res, err := http.Get(path)
	if err != nil {
		return zero, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return zero, fmt.Errorf("status error: %v", res.Status)
	}

	var result R
	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&result); err != nil {
		return zero, fmt.Errorf("decoding error: %v", err)
	}

	data, err := json.Marshal(result)
	if err != nil {
		return zero, fmt.Errorf("encoding error: %v", err)
	}
	c.cache.Add(path, data)

	return result, nil
}
