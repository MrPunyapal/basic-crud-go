package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	options := []laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":           "testing",
			"APP_DEBUG":         "true",
			"APP_KEY":           "base64:dGVzdGluZy1vbmx5LWFwcC1rZXktMzItYnl0ZXMhIQ==",
			"BCRYPT_ROUNDS":     "4",
			"CACHE_STORE":       "memory",
			"DATABASE_URL":      "sqlite::memory:",
			"FEATURE_STORE":     "memory",
			"OTEL_SDK_DISABLED": "true",
			"QUEUE_CONNECTION":  "sync",
			"SESSION_DRIVER":    "memory",
		}),
		laraveltest.RefreshDatabase,
	}
	options = append(options, with...)
	return laraveltest.New(t, bootstrap.Options(), options...)
}
