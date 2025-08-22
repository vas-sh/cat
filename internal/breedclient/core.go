package breedclient

import "net/http"

type client struct {
	httpClient *http.Client
	rootURL    string
}

func New(httpClient *http.Client, rootURL string) *client {
	return &client{
		httpClient: httpClient,
		rootURL:    rootURL,
	}
}
