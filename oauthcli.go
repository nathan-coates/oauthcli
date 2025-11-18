package oauthcli

type OAuthSessionHandler interface {
	FetchToken() (string, error)
	CheckAuth() (bool, error)
	ReAuth() (string, error)
}

type Options struct {
	ClientId     string
	ClientSecret string
	Scopes       []string
}

func NewSessionHandler(provider string, options Options) OAuthSessionHandler {
	return nil
}
