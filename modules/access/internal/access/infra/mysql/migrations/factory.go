package migrations

import (
	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
)

func Database(client mysql.ClientContext) []migrator.Migration {
	m := make([]migrator.Migration, 0, len(migrations))
	for _, buildFunc := range migrations {
		m = append(m, buildFunc(client))
	}
	return m
}

type mysqlMigration func(client mysql.ClientContext) migrator.Migration

var migrations = []mysqlMigration{
	Version1793990101,
	Version1793990102,
	Version1793990103,
	Version1793990104,
	Version1793990105,
	Version1793990106,
	Version1795805954,
}
