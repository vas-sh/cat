package breedclient

import (
	"context"
	"encoding/json"
	"net/http"
)

type Breed struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (c *client) Validate(ctx context.Context, breed string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.rootURL+"/breeds", nil)
	if err != nil {
		return false, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	var breeds []Breed
	err = json.NewDecoder(resp.Body).Decode(&breeds)
	if err != nil {
		return false, err
	}
	for i := range breeds {
		if breeds[i].Name == breed {
			return true, nil
		}
	}
	return false, nil
}
