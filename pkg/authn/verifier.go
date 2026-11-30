package authn

type AccessTokenVerifier interface {
	ParseAccessToken(raw string) (*AccessClaims, error)
}
