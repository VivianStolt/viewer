package api

import (
	"net/http"
	"time"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/config"
)

var client = &http.Client{Timeout: 10 * time.Second} // 10 second timeout, incase api doesn't respond. Therefore database doesn't get locked up.

func FetchApi(endpoint string) (*http.Response, error) {
	response, err := client.Get(config.API + endpoint)
	if err != nil {
		return nil, err
	}
	return response, nil
}
