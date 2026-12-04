package integration_tests

import (
	"os"
	"testing"

	"github.com/distributed-programming-2026/lib/common/testenv"
)

var env *testenv.Environment

func TestMain(m *testing.M) {
	os.Exit(testenv.Main(m, &env,
		testenv.Module{Name: "account", Commands: []string{testenv.CommandService}},
		testenv.Module{Name: "cinemareg",
			Commands: []string{testenv.CommandService, testenv.CommandMessageHandler},
			Env:      map[string]string{"ACCOUNT_GRPC_ADDRESS": "account-service:8081"},
		},
	))
}
