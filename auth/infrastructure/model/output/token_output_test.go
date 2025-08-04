package output

import "testing"

func TestNewTokenOutput(t *testing.T) {
	t.Parallel()

	tokenOutput := NewTokenOutput("access_token", "refresh_token")
	if tokenOutput.AccessToken != "access_token" {
		t.Errorf("expected access token to be 'access_token', got '%s'", tokenOutput.AccessToken)
	}
	if tokenOutput.RefreshToken != "refresh_token" {
		t.Errorf("expected refresh token to be 'refresh_token', got '%s'", tokenOutput.RefreshToken)
	}
}
