package models

// AuthInput contains credentials for registration and login.
type AuthInput struct {
	Login    string
	Password string
}

// TokenPair contains issued access and refresh tokens.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
}
