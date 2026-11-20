package main

import (
	"github.com/distributed-programming-2026/go-sdk/pkg/event"

	"github.com/distributed-programming-2026/lib/common/grpcx"
	"github.com/distributed-programming-2026/lib/common/uowx"

	appquery "group/internal/group/app/query"
	appservice "group/internal/group/app/service"
	"group/internal/group/config"
	domainservice "group/internal/group/domain/service"
	"group/internal/group/infra/account"
	infraevent "group/internal/group/infra/event"
	"group/internal/group/infra/mysql/query"
	"group/internal/group/infra/mysql/repository"
)

type services struct {
	service      *appservice.GroupService
	moduleShare  *appservice.ModuleShareService
	queryService appquery.GroupQueryService
}

func newServices(conf config.Env, db *database, dispatcher event.Dispatcher) (*services, grpcx.Connections, error) {
	var conns grpcx.Connections
	accountConn, err := conns.Dial(conf.Account.GRPCAddress)
	if err != nil {
		return nil, nil, err
	}

	unitOfWork := uowx.NewUnitOfWork(db.unit)
	eventDispatcher := infraevent.NewDispatcher(infraevent.NewDispatcherFactory(appID, dispatcher))
	groupService := appservice.NewGroupService(
		unitOfWork,
		account.NewClient(accountConn, conf.Account.Timeout),
		domainservice.NewGroupService(
			repository.NewGroupRepository(db.unit),
			repository.NewMembershipRepository(db.unit),
			eventDispatcher,
		),
	)
	return &services{
		service:      groupService,
		moduleShare:  appservice.NewModuleShareService(unitOfWork, groupService, eventDispatcher),
		queryService: query.NewGroupQueryService(db.unit),
	}, conns, nil
}
