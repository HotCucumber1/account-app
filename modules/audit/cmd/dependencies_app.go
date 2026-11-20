package main

import (
	auditapp "audit/internal/audit/app"
	"audit/internal/audit/infra/mysql/repository"
)

func newService(db *database) *auditapp.Service {
	return auditapp.NewService(
		db.unit,
		repository.NewEventRepository(db.unit),
	)
}
