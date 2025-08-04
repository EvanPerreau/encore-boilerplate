package interfaces

type TokenGenerationService interface {
	GenerateAccessToken(userID int, permissions []string) (string, error)
	GenerateRefreshToken(userID int, permissions []string) (string, error)
}
