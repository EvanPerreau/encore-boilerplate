package output

type TokenOutput struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func NewTokenOutput(accessToken, refreshToken string) *TokenOutput {
	return &TokenOutput{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}
}
