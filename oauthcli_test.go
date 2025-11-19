package oauthcli

import (
	"oauthcli/internal/github"
	"os"
	"testing"

	"github.com/joho/godotenv"
)

func TestGithubProvider(test *testing.T) {
	err := godotenv.Load()
	if err != nil {
		test.Error(err)
	}

	handler, err := NewSessionHandler(Github, github.Options{
		ClientId:     os.Getenv("GITHUB_CLIENT_ID"),
		ClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
		Login:        os.Getenv("GITHUB_LOGIN"),
	}, ":8080")
	if err != nil {
		test.Error(err)
	}

	test.Run("Test Github", func(t *testing.T) {
		token, tErr := handler.FetchToken()
		if tErr != nil {
			test.Error(tErr)
		}

		test.Log(token)
	})
}
