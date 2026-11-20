package e2e

import (
	"os"
	"testing"

	"github.com/distributed-programming-2026/lib/common/testenv"
)

const (
	moduleID     = "access"
	actionAccess = "access"
)

const seededAdmin = "0190b3f6-0000-7000-8000-00000000ad01"

var env *testenv.Environment

func TestMain(m *testing.M) {
	os.Exit(testenv.Main(m, &env,
		testenv.Module{Name: "account", Commands: []string{testenv.CommandService}},
		testenv.Module{Name: "group"},
		testenv.Module{Name: moduleID, Env: map[string]string{
			"SEED_ADMIN_ACCOUNT_ID": seededAdmin,
		}},
	))
}
