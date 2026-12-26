package tests

import (
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func Create[M any](t testing.TB, client *laraveltest.Client, f *factory.Factory[M], states ...func(m *M)) M {
	t.Helper()

	m, err := f.Create(client.Context(), states...)
	if err != nil {
		t.Fatalf("creating %T with factory: %v", m, err)
	}
	return m
}

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"DATABASE_URL":         "sqlite::memory:",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
