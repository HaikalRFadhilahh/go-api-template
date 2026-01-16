package database

import "github.com/google/wire"

var MysqlDatabaseSet = wire.NewSet(NewMysqlDatabase)
