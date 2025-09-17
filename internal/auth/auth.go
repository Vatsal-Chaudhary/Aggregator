package auth

import (
	"errors"
	"net/http"
	"strings"
)

// GetApiKey extracts the API key from the request headers.
// Example :
// Authorization:
// Authorization: ApiKey {api_key_value}
func GetApiKey(headers http.Header) (string, error) {
	val := headers.Get("Authorization")
	if val == "" {
		return "", errors.New("no authorization header")
	}
	vals := strings.Split(val, " ")
	if len(vals) != 2 || vals[0] != "ApiKey" {
		return "", errors.New("malformed authorization header")
	}
	return vals[1], nil
}
