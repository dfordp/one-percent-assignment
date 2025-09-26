package client

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

const baseURL = "https://jsonplaceholder.typicode.com"

func Fetch(resource string, id string) ([]byte, error) {
	url := fmt.Sprintf("%s/%s/%s", baseURL, resource, id)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream returned %d", resp.StatusCode)
	}

	return ioutil.ReadAll(resp.Body)
}
