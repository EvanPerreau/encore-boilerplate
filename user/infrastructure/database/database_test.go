package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetUserDb_ReturnsExpectedDatabase(t *testing.T) {
	// on vérifie que GetUserDb() retourne bien le userdb configuré
	db := GetUserDb()
	assert.NotNil(t, db)
	assert.Equal(t, userdb, db)
}
