package shared

import (
	"errors"
	"net/url"
)

// CodeExchangeResponse represents the response from the authorization code exchange endpoint
type CodeExchangeResponse struct {
	Code  string `url:"code"`
	State string `url:"state"`
}

// InterpretCodeExchangeResponse parses the response from the authorization code exchange endpoint
func InterpretCodeExchangeResponse(response string) (CodeExchangeResponse, error) {
	exchangeResponse := CodeExchangeResponse{}

	urlValues, err := url.ParseQuery(response)
	if err != nil {
		return exchangeResponse, err
	}

	code := urlValues.Get("code")
	if code == "" {
		return exchangeResponse, errors.New("missing code")
	}

	state := urlValues.Get("state")
	if state == "" {
		return exchangeResponse, errors.New("missing state")
	}

	exchangeResponse.Code = code
	exchangeResponse.State = state
	return exchangeResponse, nil
}

// TokenResponse represents the response from the token endpoint
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}
