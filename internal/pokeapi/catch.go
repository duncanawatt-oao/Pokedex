package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

func (c *Client) Catch(pageURL string) (Pokemon, error) {
	url := pageURL

	val, ok := c.cache.Get(url)
	if ok {
		cacheResp := Pokemon{}
		err := json.Unmarshal(val, &cacheResp)
		if err != nil {
			return Pokemon{}, err 
		}
		return cacheResp, nil
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return Pokemon{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return Pokemon{}, fmt.Errorf("bad status code: %v", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, err
	}

	c.cache.Add(url, data)

	theCatch := Pokemon{}
	err = json.Unmarshal(data, &theCatch)
	if err != nil {
		return Pokemon{}, err
	}

	return theCatch, nil

}

