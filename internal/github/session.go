package github

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"oauthcli/internal/localserver"
	"oauthcli/internal/shared"
	"time"
)

const (
	authorizationUrl = "https://github.com/login/oauth/authorize"
	tokenUrl         = "https://github.com/login/oauth/access_token"
)

type tokenExchangeResponse struct {
	shared.TokenResponse

	RefreshToken          string `json:"refresh_token"`
	RefreshTokenExpiresIn int    `json:"refresh_token_expires_in"`
	Scope                 string `json:"scope"`
}

type Options struct {
	ClientId     string
	ClientSecret string
	Login        string
}

type Session struct {
	clientId     string
	clientSecret string
	login        string
	redirectUri  string

	accessToken          string
	accessTokenExpiresIn int

	refreshToken          string
	refreshTokenExpiresIn int

	tokensCreatedAt time.Time

	localServer *localserver.LocalServer

	shared.PkceRequest
	shared.PkceExchange
}

func NewSession(options Options, localServer *localserver.LocalServer) *Session {
	return &Session{
		clientId:     options.ClientId,
		clientSecret: options.ClientSecret,
		login:        options.Login,
		localServer:  localServer,
		redirectUri:  localServer.Address(),
	}
}

func (s *Session) generatePkceComponents() error {
	req, res, err := shared.GeneratePkceComponents(shared.PkceS256)
	if err != nil {
		return err
	}

	s.PkceRequest = req
	s.PkceExchange = res
	return nil
}

func (s *Session) createAuthUrl(state string) string {
	return shared.CreateAuthorizationCodeRequestUri(
		authorizationUrl,
		s.clientId,
		s.redirectUri,
		[]string{},
		state,
		s.PkceRequest,
		map[string]string{
			"login": s.login,
		},
	)
}

func (s *Session) createExchangeUri(code string) string {
	return shared.CreateAuthorizationCodeExchangeUri(
		tokenUrl,
		code,
		s.redirectUri,
		s.clientId,
		s.clientSecret,
		s.PkceExchange,
	)
}

func (s *Session) FetchToken() (string, error) {
	state, err := shared.GenerateState()
	if err != nil {
		return "", err
	}

	err = s.generatePkceComponents()
	if err != nil {
		return "", err
	}

	authUrl := s.createAuthUrl(state)

	err = shared.OpenUrl(authUrl)
	if err != nil {
		return "", err
	}

	code, err := s.localServer.Run(state)
	if err != nil {
		return "", err
	}

	exchangeUrl := s.createExchangeUri(code)
	
	req, err := http.NewRequest("POST", exchangeUrl, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to perform request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API Error: %s - %s", resp.Status, string(bodyBytes))
	}

	var tkResponse tokenExchangeResponse
	err = json.NewDecoder(resp.Body).Decode(&tkResponse)
	if err != nil {
		return "", err
	}

	s.accessToken = tkResponse.AccessToken
	s.refreshToken = tkResponse.RefreshToken
	s.accessTokenExpiresIn = tkResponse.ExpiresIn
	s.refreshTokenExpiresIn = tkResponse.RefreshTokenExpiresIn
	s.tokensCreatedAt = time.Now()

	return s.accessToken, nil
}

func (s *Session) CheckAuth() (bool, error) {
	//TODO implement me
	panic("implement me")
}

func (s *Session) ReAuth() (string, error) {
	//TODO implement me
	panic("implement me")
}
