package oauthcli

import (
	"errors"
	"oauthcli/internal/github"
	"oauthcli/internal/localserver"
)

type SessionHandler interface {
	FetchToken() (string, error)
	CheckAuth() (bool, error)
	ReAuth() (string, error)
}

type Provider string

const (
	Github Provider = "github"
)

func NewSessionHandler(provider Provider, options any, address string) (SessionHandler, error) {
	ls, err := localserver.NewLocalServer(address)
	if err != nil {
		return nil, err
	}

	switch provider {
	case Github:
		localOptions, ok := options.(github.Options)
		if !ok {
			return nil, errors.New("invalid options")
		}

		return github.NewSession(localOptions, ls), nil
	default:
		return nil, errors.New("unsupported provider")
	}
}
