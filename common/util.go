package common

import (
	"log"
	"net/url"
)

func MustParseURL(urlStr string) *url.URL {
	res, err := url.Parse(urlStr)
	if err != nil {
		log.Fatalf("Failed to parse URL %s: %v", urlStr, err)
	}
	return res
}
