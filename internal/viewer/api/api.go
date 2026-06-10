package api

import (
	"net/http"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/config"
)

func FetchApi(endpoint string) (*http.Response, error) {
	response, err := http.Get(config.API + endpoint)
	if err != nil {
		return nil, err
	}
	return response, nil
}
