package dto

type AuthInput struct {
	Login    string
	Password string
}

type JWT struct {
	AccessToken  string
	RefreshToken string
}
