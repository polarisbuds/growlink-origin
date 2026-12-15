package lineworks

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	unsetEnv := setEnv()
	code := m.Run()
	unsetEnv()
	os.Exit(code)
}

func setEnv() func() {
	os.Setenv(envClientID, "ENV_CLIENT_ID")
	os.Setenv(envClientSecret, "ENV_CLIENT_SECRET")
	os.Setenv(envServiceAccount, "ENV_SERVICE_ACCOUNT")
	os.Setenv(envPrivateKeyPath, "ENV_PRIVATE_KEY_PATH")
	os.Setenv(envBotID, "ENV_BOT_ID")
	os.Setenv(envAPIBase, "ENV_API_BASE")
	os.Setenv(envTokenURL, "ENV_TOKEN_URL")
	os.Setenv(envScope, "ENV_SCOPE")

	return func() {
		os.Unsetenv(envClientID)
		os.Unsetenv(envClientSecret)
		os.Unsetenv(envServiceAccount)
		os.Unsetenv(envPrivateKeyPath)
		os.Unsetenv(envBotID)
		os.Unsetenv(envAPIBase)
		os.Unsetenv(envTokenURL)
		os.Unsetenv(envScope)
	}
}
