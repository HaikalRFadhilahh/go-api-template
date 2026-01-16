package controller

import (
	"github.com/google/wire"
	"github.com/haikalrfadhilahh/go-api-template/internal/repository"
)

var UserControllerSet = wire.NewSet(repository.UserRepositorySet, NewUserController)
