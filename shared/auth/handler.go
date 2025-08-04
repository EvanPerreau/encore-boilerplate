package auth

import (
	"context"

	"encore.app/shared/jwt"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
)

//encore:authhandler
func AuthHandler(ctx context.Context, token string) (auth.UID, error) {
	data, err := jwt.VerifyToken(token)
	if err != nil {
		return "", &errs.Error{
			Code:    errs.Unauthenticated,
			Message: err.Error(),
		}
	}
	if data["id"] == nil {
		return "", &errs.Error{
			Code:    errs.Unauthenticated,
			Message: "can't get user id from token",
		}
	}
	return auth.UID(data["id"].(string)), nil
}
