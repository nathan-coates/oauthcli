package shared

import (
	"net/url"
	"strings"
)

// CreateAuthorizationCodeRequestUri creates the authorization code request uri.
func CreateAuthorizationCodeRequestUri(
	endpoint string,
	clientId string,
	redirectUri string,
	scopes []string,
	state string,
	pkceCodeChallenge string,
	pkceCodeChallengeMethod PkceCodeChallengeMethod,
	additional map[string]string,

) string {
	params := url.Values{}
	params.Add("response_type", "code")
	params.Add("client_id", clientId)
	params.Add("redirect_uri", redirectUri)
	params.Add("scope", strings.Join(scopes, " "))
	params.Add("state", state)
	params.Add("code_challenge", pkceCodeChallenge)
	params.Add("code_challenge_method", string(pkceCodeChallengeMethod))

	for key, value := range additional {
		params.Add(key, value)
	}

	return endpoint + "?" + params.Encode()
}

// CreateAuthorizationCodeExchangeUri creates the authorization code exchange uri.
func CreateAuthorizationCodeExchangeUri(
	code string,
	redirectUri string,
	clientId string,
	clientSecret string,
	pkceCodeVerifier string,
) string {

	params := url.Values{}
	params.Add("grant_type", "authorization_code")
	params.Add("code", code)
	params.Add("redirect_uri", redirectUri)
	params.Add("client_id", clientId)
	params.Add("client_secret", clientSecret)
	params.Add("code_verifier", pkceCodeVerifier)

	return params.Encode()
}
