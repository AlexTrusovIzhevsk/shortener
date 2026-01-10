package common

import (
	"errors"
	"net/url"
)

func ValidateUrl(link string) error {
	parsedUrl, err := url.Parse(link)
	if err != nil {
		return err
	}
	if parsedUrl.Scheme != "http" && parsedUrl.Scheme != "https" {
		return errors.New("invalid URL scheme: " + parsedUrl.Scheme)
	}
	return nil
}
