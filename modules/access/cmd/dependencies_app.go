package main

import (
	"context"
	"log/slog"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	"github.com/distributed-programming-2026/lib/common/grpcx"

	"github.com/distributed-programming-2026/lib/common/uowx"

	"access/internal/access/app"
	appquery "access/internal/access/app/query"
	appservice "access/internal/access/app/service"
	"access/internal/access/config"
	"access/internal/access/domain/model"
	domainservice "access/internal/access/domain/service"
	infraaccount "access/internal/access/infra/account"
	infraevent "access/internal/access/infra/event"
	infragroup "access/internal/access/infra/group"
	"access/internal/access/infra/mysql/query"
	"access/internal/access/infra/mysql/repository"
)

type services struct {
	service      *appservice.AccessService
	membership   *appservice.GroupMembershipService
	queryService appquery.AccessQueryService
}

func newServices(conf config.Env, db *database, dispatcher event.Dispatcher) (*services, grpcx.Connections, error) {
	var conns grpcx.Connections
	accountConn, err := conns.Dial(conf.Account.GRPCAddress)
	if err != nil {
		return nil, nil, err
	}
	groupConn, err := conns.Dial(conf.Group.GRPCAddress)
	if err != nil {
		return nil, nil, err
	}

	unitOfWork := uowx.NewUnitOfWork(db.unit)
	eventDispatcher := infraevent.NewDispatcher(infraevent.NewDispatcherFactory(appID, dispatcher))
	roles := repository.NewRoleRepository(db.unit)
	assignments := repository.NewAssignmentRepository(db.unit)
	sources := repository.NewSourceRepository(db.unit)
	accessService := domainservice.NewAccessService(
		roles,
		repository.NewPermissionRepository(db.unit),
		assignments,
		sources,
		eventDispatcher,
	)
	queryService := query.NewAccessQueryService(db.unit)
	return &services{
		service:      appservice.NewAccessService(unitOfWork, infragroup.NewClient(groupConn, conf.Group.Timeout), accessService),
		membership:   appservice.NewGroupMembershipService(unitOfWork, assignments, sources, infraaccount.NewClient(accountConn, conf.Account.Timeout), accessService, eventDispatcher),
		queryService: queryService,
	}, conns, nil
}

func seedAdmin(ctx context.Context, logger *slog.Logger, conf config.Seed, s *services) error {
	if conf.AdminAccountID == "" {
		return nil
	}
	accountID, err := uuid.Parse(conf.AdminAccountID)
	if err != nil {
		return err
	}
	err = s.service.GrantRole(ctx, app.AssignmentInput{
		Subject: model.Subject{Type: model.SubjectUser, ID: accountID},
		RoleID:  model.PlatformAdminRoleID,
	})
	if err != nil {
		return err
	}
	logger.InfoContext(ctx, "platform admin seeded", slog.String("account_id", accountID.String()))
	return nil
}
