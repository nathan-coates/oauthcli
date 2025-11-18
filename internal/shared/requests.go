package shared

import (
	"net/url"
	"strings"
)

// CreateAuthorizationCodeRequestUri creates the authorization code request uri.
//
// PKCE parameters are optional.
func CreateAuthorizationCodeRequestUri(
	endpoint string,
	clientId string,
	redirectUri string,
	scopes []string,
	state string,
	pkce ...PkceRequest,
) string {
	params := url.Values{}
	params.Add("response_type", "code")
	params.Add("client_id", clientId)
	params.Add("redirect_uri", redirectUri)
	params.Add("scope", strings.Join(scopes, " "))
	params.Add("state", state)

	if len(pkce) > 0 {
		params.Add("code_challenge", pkce[0].CodeChallenge)
		params.Add("code_challenge_method", string(pkce[0].CodeChallengeMethod))
	}

	return endpoint + "?" + params.Encode()
}

// CreateAuthorizationCodeExchangeUri creates the authorization code exchange uri.
//
// PKCE parameters are optional.
func CreateAuthorizationCodeExchangeUri(
	endpoint string,
	code string,
	redirectUri string,
	clientId string,
	clientSecret string,
	pkce ...PkceExchange,
) string {

	params := url.Values{}
	params.Add("grant_type", "authorization_code")
	params.Add("code", code)
	params.Add("redirect_uri", redirectUri)
	params.Add("client_id", clientId)
	params.Add("client_secret", clientSecret)

	if len(pkce) > 0 {
		params.Add("code_verifier", pkce[0].CodeVerifier)
	}

	return endpoint + "?" + params.Encode()
}
