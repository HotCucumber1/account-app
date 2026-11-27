package main

import (
	"github.com/distributed-programming-2026/lib/common/grpcx"

	"notification/internal/notification/app"
	"notification/internal/notification/config"
	infraaccount "notification/internal/notification/infra/account"
	inframailer "notification/internal/notification/infra/mailer"
)

type services struct {
	service  *app.Service
	accounts infraaccount.Provider
}

func newServices(conf config.Env, db *database) (*services, grpcx.Connections, error) {
	var conns grpcx.Connections
	accountConn, err := conns.Dial(conf.Account.GRPCAddress)
	if err != nil {
		return nil, nil, err
	}
	accounts := infraaccount.NewClient(accountConn, conf.Account.Timeout)

	mailer := inframailer.New(inframailer.Config{
		Host:     conf.SMTP.Host,
		Port:     conf.SMTP.Port,
		From:     conf.SMTP.From,
		Username: conf.SMTP.Username,
		Password: conf.SMTP.Password,
		Timeout:  conf.SMTP.Timeout,
	})
	service := app.NewService(db.unit, mailer)
	return &services{service: service, accounts: accounts}, conns, nil
}
