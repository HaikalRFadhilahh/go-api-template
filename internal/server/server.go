package server

import (
	"fmt"
	"net/http"

	"github.com/charmbracelet/log"

	"github.com/gorilla/mux"
	"github.com/haikalrfadhilahh/go-api-template/helper"
	"github.com/haikalrfadhilahh/go-api-template/internal/apperror"
	"github.com/haikalrfadhilahh/go-api-template/internal/middleware"
)

type APIServer struct {
	Address string
	Port    string
	AppUrl  string
}

func (as *APIServer) Init() {
	// Wire Inject
	userController, _ := initializeUserController()

	// New Router Mux Initialize
	r := mux.NewRouter()

	// Middleware
	r.Use(middleware.LoggingMiddleware)

	// User Handler
	r.HandleFunc("/users", helper.HandleFuncWrapper(userController.ShowDataUser))

	// Route Not Found Handler
	r.NotFoundHandler = http.HandlerFunc(helper.HandleFuncWrapper(func(w http.ResponseWriter, r *http.Request) error {
		return apperror.ErrNotFound
	}))

	// Listen and Serve Http Router
	log.Info(fmt.Sprintf("Server is Running on %s", as.AppUrl))
	if err := http.ListenAndServe(fmt.Sprintf("%s:%s", as.Address, as.Port), r); err != nil {
		log.Fatal("Server Crashed with Error :", err.Error())
	}
}
