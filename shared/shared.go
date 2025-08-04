package shared

import (
	"encore.app/shared/secrets"
)

//encore:service
type SharedService struct {
}

func initSharedService() (*SharedService, error) {
	secrets.Init()
	return &SharedService{}, nil
}
