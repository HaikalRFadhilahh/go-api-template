package controller

import (
	"net/http"

	"github.com/haikalrfadhilahh/go-api-template/helper"
	"github.com/haikalrfadhilahh/go-api-template/internal/repository"
)

type UserController struct {
	userRepository repository.UserRepository
}

func NewUserController(ur repository.UserRepository) *UserController {
	return &UserController{
		userRepository: ur,
	}
}

func (uc *UserController) ShowDataUser(w http.ResponseWriter, r *http.Request) error {
	data, err := uc.userRepository.GetDataUser()
	if err != nil {
		return err
	}

	return helper.ReturnSuccessResponse(w, helper.SuccessResponse[any]{
		StatusCode: http.StatusOK,
		Status:     "success",
		Message:    "Data Users",
		Data:       data,
	})
}
