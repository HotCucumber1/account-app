package integration_tests

import (
	"os"
	"testing"

	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/distributed-programming-2026/lib/common/testenv"
)

var env *testenv.Environment

func TestMain(m *testing.M) {
	os.Exit(testenv.MainWithContainers(m, &env, []testenv.Container{mailpitContainer()},
		testenv.Module{Name: "notification", Env: map[string]string{
			"SMTP_HOST": "mailpit",
			"SMTP_PORT": "1025",
			"SMTP_FROM": "noreply@notification.local",
		}},
	))
}

func mailpitContainer() testenv.Container {
	return testenv.Container{
		Name:         "mailpit",
		Image:        "mirror.gcr.io/axllent/mailpit:v1.24",
		ExposedPorts: []string{"1025/tcp", "8025/tcp"},
		WaitingFor:   wait.ForListeningPort("1025/tcp"),
	}
}
