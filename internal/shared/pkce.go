package shared

type PkceCodeChallengeMethod string

const (
	// PkcePlain is the PKCE challenge method without a hash
	PkcePlain PkceCodeChallengeMethod = "plain"

	// PkceS256 is the PKCE challenge method with a SHA-256 hash
	PkceS256 PkceCodeChallengeMethod = "S256"
)

// PkceRequest represents the PKCE request parameters
type PkceRequest struct {
	CodeChallenge       string
	CodeChallengeMethod PkceCodeChallengeMethod
}

// PkceExchange represents the PKCE exchange parameters
type PkceExchange struct {
	CodeVerifier string
}

func GeneratePkceComponents(challengeMethod PkceCodeChallengeMethod) (PkceRequest, PkceExchange, error) {
	codeVerifier, err := GenerateCodeVerifier()
	if err != nil {
		return PkceRequest{}, PkceExchange{}, err
	}

	codeChallenge, err := GenerateCodeChallenge(codeVerifier, challengeMethod)
	if err != nil {
		return PkceRequest{}, PkceExchange{}, err
	}

	return PkceRequest{
			CodeChallenge:       codeChallenge,
			CodeChallengeMethod: challengeMethod,
		}, PkceExchange{
			CodeVerifier: codeVerifier,
		}, nil
}
