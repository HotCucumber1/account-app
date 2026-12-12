package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/distributed-programming-2026/go-sdk/pkg/uow"
	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"notification/internal/notification/config"
	echomysql "notification/internal/notification/infra/mysql"
)

type database struct {
	db     *sql.DB
	client mysql.TransactionalClient
	unit   uow.UnitOfWorkWithRepositoryProvider[*echomysql.RepositoryProvider]
}

func openDatabase(ctx context.Context, logger *slog.Logger, conf config.Env) (_ *database, err error) {
	dsn := mysqldriver.NewConfig()
	dsn.Net = "tcp"
	dsn.Addr = conf.MySQL.Address
	dsn.DBName = conf.MySQL.Database
	dsn.User = conf.MySQL.User
	dsn.Passwd = conf.MySQL.Password
	dsn.ParseTime = true
	dsn.Timeout = conf.MySQL.ConnectTimeout
	dsn.ReadTimeout = conf.MySQL.ReadTimeout
	dsn.WriteTimeout = conf.MySQL.WriteTimeout
	dsn.Params = map[string]string{
		"charset": "utf8mb4",
	}

	parsed, err := mysqldriver.ParseDSN(dsn.FormatDSN())
	if err != nil {
		return nil, err
	}
	connector, err := mysqldriver.NewConnector(parsed)
	if err != nil {
		return nil, err
	}
	db := sql.OpenDB(connector)
	defer func() {
		if err != nil {
			err = errors.Join(err, db.Close())
		}
	}()
	db.SetMaxOpenConns(conf.MySQL.MaxConnections)
	db.SetConnMaxLifetime(conf.MySQL.ConnectionMaxLifeTime)
	db.SetConnMaxIdleTime(conf.MySQL.ConnectionMaxIdleTime)

	err = db.PingContext(ctx)
	if err != nil {
		return nil, err
	}

	client := mysql.NewTransactionalClientFromSQLx(sqlx.NewDb(db, "mysql"))
	err = migrateDatabase(ctx, logger, client)
	if err != nil {
		return nil, err
	}

	unit := uow.NewUnitOfWork(mysql.NewConnectionPool(client), echomysql.NewRepositoryProvider)
	return &database{
		db:     db,
		client: client,
		unit:   unit,
	}, nil
}

func (d *database) Close() error {
	return d.db.Close()
}
