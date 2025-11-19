package shared

type PkceCodeChallengeMethod string

const (
	// PkcePlain is the PKCE challenge method without a hash
	PkcePlain PkceCodeChallengeMethod = "plain"

	// PkceS256 is the PKCE challenge method with a SHA-256 hash
	PkceS256 PkceCodeChallengeMethod = "S256"
)

type PkceComponents struct {
	CodeChallenge       string
	CodeChallengeMethod PkceCodeChallengeMethod
	CodeVerifier        string
}

func GeneratePkceComponents(challengeMethod PkceCodeChallengeMethod) (PkceComponents, error) {
	codeVerifier, err := GenerateCodeVerifier()
	if err != nil {
		return PkceComponents{}, err
	}

	codeChallenge, err := GenerateCodeChallenge(codeVerifier, challengeMethod)
	if err != nil {
		return PkceComponents{}, err
	}

	return PkceComponents{
		CodeChallenge:       codeChallenge,
		CodeChallengeMethod: challengeMethod,
		CodeVerifier:        codeVerifier,
	}, nil
}
