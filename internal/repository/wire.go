package repository

import (
	"github.com/google/wire"
	"github.com/haikalrfadhilahh/go-api-template/internal/database"
)

var UserRepositorySet = wire.NewSet(database.MysqlDatabaseSet, NewUserRepository)
