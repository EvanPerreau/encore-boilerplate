package shared

import (
	"testing"

	"encore.app/shared/secrets"
	"github.com/stretchr/testify/assert"
)

func TestInitSharedService_Success(t *testing.T) {
	originalInit := secrets.Init
	defer func() { secrets.Init = originalInit }()

	called := false
	secrets.Init = func() {
		called = true
	}

	svc, err := initSharedService()
	assert.NoError(t, err)
	assert.NotNil(t, svc)
	assert.True(t, called, "secrets.Init should have been called")
}
