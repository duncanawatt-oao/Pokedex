package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

func (c *Client) GetLocation(locationName string) (Location, error) {
	url := baseURL + "/location-area/" + locationName

	val, ok := c.cache.Get(url)
	if ok {
		cacheResp := Location{}
		err := json.Unmarshal(val, &cacheResp)
		if err != nil {
			return Location{}, err 
		}
		return cacheResp, nil
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return Location{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return Location{}, fmt.Errorf("bad status code: %v", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return Location{}, err
	}

	c.cache.Add(url, data)

	locationResp := Location{}
	err = json.Unmarshal(data, &locationResp)
	if err != nil {
		return Location{}, err
	}

	return locationResp, nil

}

