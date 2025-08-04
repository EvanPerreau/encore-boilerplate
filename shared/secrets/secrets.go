package secrets

import (
	"os"

	"encore.dev/rlog"
	"github.com/joho/godotenv"
)

var Init = func() {
	err := godotenv.Load()
	if err != nil {
		rlog.Error("⚠️  .env isn't loaded (the file might be missing)")
	} else {
		rlog.Info("✅ .env is loaded")
	}
}

var GetSecret = func(key string) string {
	return os.Getenv(key)
}
