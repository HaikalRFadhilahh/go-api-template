//go:build wireinject
// +build wireinject

package server

import (
	"github.com/google/wire"
	"github.com/haikalrfadhilahh/go-api-template/internal/controller"
)

func initializeUserController() (*controller.UserController, error) {
	wire.Build(controller.UserControllerSet)
	return nil, nil
}
