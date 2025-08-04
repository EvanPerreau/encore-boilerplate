package secrets

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInit(t *testing.T) {
	oldEnv := os.Environ()
	defer func() {
		for _, e := range oldEnv {
			pair := splitEnvVar(e)
			os.Setenv(pair[0], pair[1])
		}
	}()

	// Create a temporary .env file
	envContent := "TEST_KEY=mocked_value"
	err := os.WriteFile(".env", []byte(envContent), 0644)
	assert.NoError(t, err, "Writting .env file failed")
	defer os.Remove(".env")

	Init()

	val := os.Getenv("TEST_KEY")
	assert.Equal(t, "mocked_value", val, "TEST_KEY value is not correct")
}

func TestGetSecret(t *testing.T) {
	os.Setenv("SECRET_KEY", "super_secret")
	defer os.Unsetenv("SECRET_KEY")

	value := GetSecret("SECRET_KEY")
	assert.Equal(t, "super_secret", value, "GetSecret returned the wrong value")
}

func TestInit_MissingDotEnv(t *testing.T) {
	_ = os.Remove(".env")

	Init()

	// Output:
	// ⚠️  .env isn't loaded (the file might be missing)
}

// splitEnvVar is a helper for restoring environment
func splitEnvVar(env string) [2]string {
	for i := 0; i < len(env); i++ {
		if env[i] == '=' {
			return [2]string{env[:i], env[i+1:]}
		}
	}
	return [2]string{env, ""}
}
